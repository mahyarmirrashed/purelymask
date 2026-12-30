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

export type AliasWithOwner = Alias & {
  ownerId: number;
  ownerUsername: string;
};

export type CreateAliasParameters = {
  domain: string;
  mode: string;
  site: string;
  destination: string;
  note: string;
};

export type Me = {
  id: number;
  username: string;
  role: "admin" | "user";
  defaultDestination: string;
};

export type User = {
  id: number;
  username: string;
  role: "admin" | "user";
  state: "enabled" | "disabled";
};
