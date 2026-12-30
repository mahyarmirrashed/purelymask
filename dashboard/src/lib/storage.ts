export type PendingLogin = {
  clientId: string;
  tokenEndpoint: string;
  audience: string;
  verifier: string;
  state: string;
};

export type Session = {
  clientId: string;
  tokenEndpoint: string;
  accessToken: string;
  refreshToken: string;
  expiresAt: number;
};

const sessionKey = "purelymask.session";
const pendingLoginKey = "purelymask.pendingLogin";
const loggedOutKey = "purelymask.loggedOut";

export function forgetSession(): void {
  localStorage.removeItem(sessionKey);
}

export function loadSession(): Session | undefined {
  const text = localStorage.getItem(sessionKey);

  return text ? (JSON.parse(text) as Session) : undefined;
}

export function saveSession(session: Session): void {
  localStorage.setItem(sessionKey, JSON.stringify(session));
}

export function consumePendingLogin(): PendingLogin | undefined {
  const text = sessionStorage.getItem(pendingLoginKey);
  sessionStorage.removeItem(pendingLoginKey);

  return text ? (JSON.parse(text) as PendingLogin) : undefined;
}

export function savePendingLogin(pending: PendingLogin): void {
  sessionStorage.setItem(pendingLoginKey, JSON.stringify(pending));
}

export function forgetLogout(): void {
  localStorage.removeItem(loggedOutKey);
}

export function hasLoggedOut(): boolean {
  return localStorage.getItem(loggedOutKey) !== null;
}

export function saveLogout(): void {
  localStorage.setItem(loggedOutKey, "true");
}
