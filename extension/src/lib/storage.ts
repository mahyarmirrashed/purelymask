export type Token = {
  accessToken: string;
  refreshToken: string;
  expiresAt: number;
};

export type Settings = {
  serverUrl: string;
  issuer: string;
  clientId: string;
  audience: string;
  tokenEndpoint?: string;
  token?: Token;
};

const settingsKey = "settings";

export async function loadSettings(): Promise<Settings | undefined> {
  const stored = await browser.storage.local.get(settingsKey);

  return stored[settingsKey] as Settings | undefined;
}

export async function saveSettings(settings: Settings): Promise<void> {
  await browser.storage.local.set({ [settingsKey]: settings });
}
