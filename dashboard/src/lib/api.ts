import { accessToken, LoginRequiredError } from "./auth";
import { httpStatus } from "./status";
import { forgetSession } from "./storage";
import type {
  Alias,
  AliasWithOwner,
  CreateAliasParameters,
  Me,
  User,
} from "./types";

export class RequestError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

export async function getMe(): Promise<Me> {
  return request<Me>("GET", "/v1/me");
}

export async function updateDefaultDestination(
  defaultDestination: string,
): Promise<Me> {
  return request<Me>("PATCH", "/v1/me", { defaultDestination });
}

export async function createAlias(
  parameters: CreateAliasParameters,
): Promise<Alias> {
  return request<Alias>("POST", "/v1/aliases", parameters);
}

export async function deleteAlias(id: number): Promise<void> {
  await request<void>("DELETE", `/v1/aliases/${id}`);
}

export async function disableAlias(id: number): Promise<Alias> {
  return request<Alias>("POST", `/v1/aliases/${id}/disable`);
}

export async function enableAlias(id: number): Promise<Alias> {
  return request<Alias>("POST", `/v1/aliases/${id}/enable`);
}

export async function getAlias(id: number): Promise<Alias> {
  return request<Alias>("GET", `/v1/aliases/${id}`);
}

export async function listAliases(): Promise<Alias[]> {
  return request<Alias[]>("GET", "/v1/aliases");
}

export async function listAllAliases(): Promise<AliasWithOwner[]> {
  return request<AliasWithOwner[]>("GET", "/v1/admin/aliases");
}

export async function updateAliasNote(
  id: number,
  note: string,
): Promise<Alias> {
  return request<Alias>("PATCH", `/v1/aliases/${id}`, { note });
}

export async function approveDomain(name: string): Promise<void> {
  await request<void>("PUT", `/v1/domains/${encodeURIComponent(name)}`);
}

export async function unapproveDomain(name: string): Promise<void> {
  await request<void>("DELETE", `/v1/domains/${encodeURIComponent(name)}`);
}

export async function listDomains(): Promise<string[]> {
  const domains = await request<{ name: string }[]>("GET", "/v1/domains");

  return domains.map((domain) => domain.name);
}

export async function listAllDomains(): Promise<string[]> {
  const domains = await request<{ name: string }[]>("GET", "/v1/admin/domains");

  return domains.map((domain) => domain.name);
}

export async function disableUser(id: number): Promise<void> {
  await request<void>("POST", `/v1/admin/users/${id}/disable`);
}

export async function enableUser(id: number): Promise<void> {
  await request<void>("POST", `/v1/admin/users/${id}/enable`);
}

export async function listUsers(): Promise<User[]> {
  return request<User[]>("GET", "/v1/admin/users");
}

async function request<Result>(
  method: string,
  path: string,
  body?: unknown,
): Promise<Result> {
  const headers: Record<string, string> = {
    Authorization: `Bearer ${await accessToken()}`,
  };
  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }

  const response = await fetch(path, {
    method,
    headers,
    body: JSON.stringify(body),
  });

  if (response.status === httpStatus.unauthorized) {
    forgetSession();

    throw new LoginRequiredError();
  }

  if (!response.ok) {
    const failure: { error?: string } = await response.json().catch(() => ({}));

    throw new RequestError(failure.error ?? "request failed", response.status);
  }

  if (response.status === httpStatus.noContent) {
    return undefined as Result;
  }

  return (await response.json()) as Result;
}
