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
