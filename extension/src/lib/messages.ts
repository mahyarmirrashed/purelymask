export type Alias = {
  id: number;
  address: string;
  site: string;
  note: string;
  state: "pending" | "enabled" | "disabled" | "deleted";
};

export type CreateAliasParameters = {
  site: string;
  domain: string;
  mode: string;
  destination: string;
  note: string;
};

export type Session = {
  serverUrl: string;
  issuer: string;
  loggedIn: boolean;
};

export type Message =
  | { type: "session" }
  | { type: "connect"; serverUrl: string }
  | { type: "login" }
  | { type: "logout" }
  | { type: "listAliases"; site: string }
  | { type: "createAlias"; parameters: CreateAliasParameters }
  | { type: "listDomains" }
  | { type: "defaultDestination" };

export type Reply<Value> =
  | { ok: true; value: Value }
  | { ok: false; error: string };
