import { resolve } from "$app/paths";
import { challengeOf, randomString } from "./pkce";
import { httpStatus } from "./status";
import {
  consumePendingLogin,
  forgetLogout,
  forgetSession,
  hasLoggedOut,
  loadSession,
  saveLogout,
  savePendingLogin,
  saveSession,
  type PendingLogin,
  type Session,
} from "./storage";

const expiryMarginMilliseconds = 30_000;

let refreshing: Promise<string> | undefined;

class TokenRefusedError extends Error {}

export class LoginRequiredError extends Error {
  constructor() {
    super("login required");
  }
}

export function isLoggedIn(): boolean {
  return loadSession() !== undefined;
}

export async function startLogin(): Promise<void> {
  const oidcResponse = await fetch("/v1/oidc");
  if (!oidcResponse.ok) {
    throw new Error(`get oidc settings: status ${oidcResponse.status}`);
  }

  const oidc = (await oidcResponse.json()) as {
    issuer: string;
    clientId: string;
    audience: string;
  };

  const discoveryResponse = await fetch(
    `${oidc.issuer.replace(/\/+$/, "")}/.well-known/openid-configuration`,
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

  const pending: PendingLogin = {
    clientId: oidc.clientId,
    tokenEndpoint: discovery.token_endpoint,
    audience: oidc.audience,
    verifier: randomString(),
    state: randomString(),
  };
  savePendingLogin(pending);

  const authorizeUrl = new URL(discovery.authorization_endpoint);
  authorizeUrl.searchParams.set("response_type", "code");
  authorizeUrl.searchParams.set("client_id", pending.clientId);
  authorizeUrl.searchParams.set("redirect_uri", redirectUrl());
  authorizeUrl.searchParams.set("scope", "openid profile");
  authorizeUrl.searchParams.set("resource", pending.audience);
  authorizeUrl.searchParams.set("state", pending.state);
  authorizeUrl.searchParams.set(
    "code_challenge",
    await challengeOf(pending.verifier),
  );
  authorizeUrl.searchParams.set("code_challenge_method", "S256");

  if (hasLoggedOut()) {
    authorizeUrl.searchParams.set("prompt", "login");
  }

  location.assign(authorizeUrl);
}

export async function finishLogin(
  redirectedParameters: URLSearchParams,
): Promise<void> {
  const pending = consumePendingLogin();
  if (!pending) {
    throw new Error("no login in progress");
  }

  if (redirectedParameters.get("state") !== pending.state) {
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

  const session = await requestSession(
    pending.tokenEndpoint,
    pending.clientId,
    {
      grant_type: "authorization_code",
      code,
      redirect_uri: redirectUrl(),
      code_verifier: pending.verifier,
      resource: pending.audience,
    },
  );

  saveSession(session);
  forgetLogout();
}

export function logout(): void {
  forgetSession();
  saveLogout();
}

export async function accessToken(): Promise<string> {
  const session = loadSession();
  if (!session) {
    throw new LoginRequiredError();
  }

  const isFresh = session.expiresAt - Date.now() > expiryMarginMilliseconds;
  if (isFresh) {
    return session.accessToken;
  }

  refreshing ??= refresh(session).finally(() => {
    refreshing = undefined;
  });

  return refreshing;
}

async function refresh(session: Session): Promise<string> {
  try {
    const refreshed = await requestSession(
      session.tokenEndpoint,
      session.clientId,
      { grant_type: "refresh_token", refresh_token: session.refreshToken },
    );

    saveSession(refreshed);

    return refreshed.accessToken;
  } catch (error) {
    if (error instanceof TokenRefusedError) {
      forgetSession();

      throw new LoginRequiredError();
    }

    throw error;
  }
}

function redirectUrl(): string {
  return `${location.origin}${resolve("/callback")}`;
}

async function requestSession(
  tokenEndpoint: string,
  clientId: string,
  parameters: Record<string, string>,
): Promise<Session> {
  const body = new URLSearchParams({ client_id: clientId, ...parameters });

  const response = await fetch(tokenEndpoint, { method: "POST", body });
  if (!response.ok) {
    const message = `token request: status ${response.status}`;
    const isRefusal =
      response.status === httpStatus.badRequest ||
      response.status === httpStatus.unauthorized;

    throw isRefusal ? new TokenRefusedError(message) : new Error(message);
  }

  const issued = (await response.json()) as {
    access_token: string;
    refresh_token?: string;
    expires_in: number;
  };

  return {
    clientId,
    tokenEndpoint,
    accessToken: issued.access_token,
    refreshToken: issued.refresh_token ?? parameters.refresh_token ?? "",
    expiresAt: Date.now() + issued.expires_in * 1000,
  };
}
