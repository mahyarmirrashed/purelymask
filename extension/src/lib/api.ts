import { accessToken } from "./auth";
import type { Alias, CreateAliasParameters } from "./messages";
import { loadSettings } from "./storage";

export async function createAlias(
  parameters: CreateAliasParameters,
): Promise<Alias> {
  return request<Alias>("POST", "/v1/aliases", parameters);
}

export async function listAliases(site: string, state = ""): Promise<Alias[]> {
  const query = new URLSearchParams({ site, state });

  return request<Alias[]>("GET", `/v1/aliases?${query}`);
}

export async function listDomains(): Promise<string[]> {
  const domains = await request<{ name: string }[]>("GET", "/v1/domains");

  return domains.map((domain) => domain.name);
}

export async function getDefaultDestination(): Promise<string> {
  const me = await request<{ defaultDestination: string }>("GET", "/v1/me");

  return me.defaultDestination;
}

async function request<Result>(
  method: string,
  path: string,
  body?: unknown,
): Promise<Result> {
  const settings = await loadSettings();
  if (!settings) {
    throw new Error("not connected to a server");
  }

  const headers: Record<string, string> = {
    Authorization: `Bearer ${await accessToken()}`,
  };
  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }

  const response = await fetch(settings.serverUrl + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  if (!response.ok) {
    const failure = (await response.json().catch(() => ({}))) as {
      error?: string;
    };

    throw new Error(
      `${failure.error ?? "request failed"} (${response.status})`,
    );
  }

  return (await response.json()) as Result;
}
