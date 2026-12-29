import type { CreateAliasParameters } from "./types";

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
