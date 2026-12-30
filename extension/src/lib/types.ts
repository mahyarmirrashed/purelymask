export type Alias = {
  id: number;
  address: string;
  domain: string;
  destination: string;
  site: string;
  note: string;
  state: "pending" | "enabled" | "disabled" | "deleted";
  createdAt: string;
};

export type CreateAliasParameters = {
  domain: string;
  mode: string;
  site: string;
  destination: string;
  note: string;
};

export type Session = {
  serverUrl: string;
  issuer: string;
  loggedIn: boolean;
};
