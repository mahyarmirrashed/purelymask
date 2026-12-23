import type { Session } from "./messages";
import { challengeOf, randomString } from "./pkce";
import {
  loadSettings,
  saveSettings,
  type Settings,
  type Token,
} from "./storage";

const expiryMarginMilliseconds = 30_000;

let refreshing: Promise<string> | undefined;

class TokenRefusedError extends Error {}

export async function session(): Promise<Session> {
  const settings = await loadSettings();

  return {
    serverUrl: settings?.serverUrl ?? "",
    issuer: settings?.issuer ?? "",
    loggedIn: Boolean(settings?.token),
  };
}

export async function connect(serverUrl: string): Promise<void> {
  const trimmedServerUrl = serverUrl.replace(/\/+$/, "");

  const response = await fetch(`${trimmedServerUrl}/v1/oidc`);
  if (!response.ok) {
    throw new Error(`get oidc settings: status ${response.status}`);
  }

  const oidc = (await response.json()) as {
    issuer: string;
    clientId: string;
    audience: string;
  };

  // A different server or client id means the old token is not valid for it
  await saveSettings({
    serverUrl: trimmedServerUrl,
    issuer: oidc.issuer,
    clientId: oidc.clientId,
    audience: oidc.audience,
  });
}

export async function login(): Promise<void> {
  const settings = await requireSettings();

  const discoveryResponse = await fetch(
    `${settings.issuer.replace(/\/+$/, "")}/.well-known/openid-configuration`,
  );
  if (!discoveryResponse.ok) {
    throw new Error(
      `discover identity provider: status ${discoveryResponse.status}`,
    );
  }

  const discovery = (await discoveryResponse.json()) as {
    authorization_endpoint: string;
    token_endpoint: string;
  };

  const verifier = randomString();
  const state = randomString();
  const redirectUrl = browser.identity.getRedirectURL();

  const authorizeUrl = new URL(discovery.authorization_endpoint);
  authorizeUrl.searchParams.set("response_type", "code");
  authorizeUrl.searchParams.set("client_id", settings.clientId);
  authorizeUrl.searchParams.set("redirect_uri", redirectUrl);
  authorizeUrl.searchParams.set("scope", "openid");
  authorizeUrl.searchParams.set("resource", settings.audience);
  authorizeUrl.searchParams.set("state", state);
  authorizeUrl.searchParams.set("code_challenge", await challengeOf(verifier));
  authorizeUrl.searchParams.set("code_challenge_method", "S256");

  const redirectedUrl = await browser.identity.launchWebAuthFlow({
    url: authorizeUrl.href,
    interactive: true,
  });

  const redirectedParameters = new URL(redirectedUrl).searchParams;
  if (redirectedParameters.get("state") !== state) {
    throw new Error("unexpected state");
  }

  const refusal = redirectedParameters.get("error");
  if (refusal) {
    throw new Error(`identity provider refused the login: ${refusal}`);
  }

  const code = redirectedParameters.get("code");
  if (!code) {
    throw new Error("missing code");
  }

  const token = await requestToken(
    discovery.token_endpoint,
    settings.clientId,
    {
      grant_type: "authorization_code",
      code,
      redirect_uri: redirectUrl,
      code_verifier: verifier,
      resource: settings.audience,
    },
  );

  await saveSettings({
    ...settings,
    tokenEndpoint: discovery.token_endpoint,
    token,
  });
}

export async function logout(): Promise<void> {
  const settings = await requireSettings();

  await saveSettings({ ...settings, token: undefined });
}

export async function accessToken(): Promise<string> {
  const settings = await loadSettings();
  if (!settings?.token) {
    throw new Error("login required");
  }

  const isFresh =
    settings.token.expiresAt - Date.now() > expiryMarginMilliseconds;
  if (isFresh) {
    return settings.token.accessToken;
  }

  // One refresh at a time, because the identity provider rotates refresh tokens
  refreshing ??= refresh(settings).finally(() => {
    refreshing = undefined;
  });

  return refreshing;
}

async function refresh(settings: Settings): Promise<string> {
  const refreshToken = settings.token?.refreshToken;
  if (!refreshToken || !settings.tokenEndpoint) {
    await replaceToken(refreshToken ?? "", undefined);

    throw new Error("login required");
  }

  try {
    const token = await requestToken(
      settings.tokenEndpoint,
      settings.clientId,
      { grant_type: "refresh_token", refresh_token: refreshToken },
    );

    await replaceToken(refreshToken, token);

    return token.accessToken;
  } catch (error) {
    if (error instanceof TokenRefusedError) {
      await replaceToken(refreshToken, undefined);

      throw new Error("login required");
    }

    throw error;
  }
}

async function replaceToken(
  usedRefreshToken: string,
  token: Token | undefined,
): Promise<void> {
  const current = await loadSettings();
  if (current?.token?.refreshToken !== usedRefreshToken) {
    throw new Error("login required");
  }

  await saveSettings({ ...current, token });
}

async function requestToken(
  tokenEndpoint: string,
  clientId: string,
  parameters: Record<string, string>,
): Promise<Token> {
  // A public client has no secret, so send the client id in the request body
  const body = new URLSearchParams({ client_id: clientId, ...parameters });

  const response = await fetch(tokenEndpoint, { method: "POST", body });
  if (!response.ok) {
    const message = `token request: status ${response.status}`;
    const isRefusal = response.status === 400 || response.status === 401;

    throw isRefusal ? new TokenRefusedError(message) : new Error(message);
  }

  const issued = (await response.json()) as {
    access_token: string;
    refresh_token?: string;
    expires_in: number;
  };

  return {
    accessToken: issued.access_token,
    refreshToken: issued.refresh_token ?? parameters.refresh_token ?? "",
    expiresAt: Date.now() + issued.expires_in * 1000,
  };
}

async function requireSettings(): Promise<Settings> {
  const settings = await loadSettings();
  if (!settings) {
    throw new Error("not connected to a server");
  }

  return settings;
}
