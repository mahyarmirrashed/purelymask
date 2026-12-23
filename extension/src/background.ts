import {
  createAlias,
  getDefaultDestination,
  listAliases,
  listDomains,
} from "./lib/api";
import { connect, login, logout, session } from "./lib/auth";
import type { Message, Reply } from "./lib/messages";

Object.assign(globalThis, { browser: globalThis.browser ?? chrome });

browser.runtime.onMessage.addListener((message, _sender, sendResponse) => {
  handle(message as Message).then(
    (value) => sendResponse({ ok: true, value } satisfies Reply<unknown>),
    (error) =>
      sendResponse({
        ok: false,
        error: error instanceof Error ? error.message : String(error),
      } satisfies Reply<unknown>),
  );

  return true;
});

browser.runtime.onStartup.addListener(updateActiveTabBadge);
browser.runtime.onInstalled.addListener(updateActiveTabBadge);

browser.tabs.onActivated.addListener(async ({ tabId }) => {
  const tab = await browser.tabs.get(tabId).catch(() => undefined);
  if (tab) {
    await updateBadge(tab);
  }
});

browser.tabs.onUpdated.addListener(async (_tabId, changeInfo, tab) => {
  if (changeInfo.url) {
    await updateBadge(tab);
  }
});

async function handle(message: Message): Promise<unknown> {
  switch (message.type) {
    case "session":
      return session();

    case "connect":
      await connect(message.serverUrl);

      return session();

    case "login":
      await login();
      await updateActiveTabBadge();

      return undefined;

    case "logout":
      await logout();
      await updateActiveTabBadge();

      return undefined;

    case "listAliases":
      return listAliases(message.site);

    case "createAlias": {
      const alias = await createAlias(message.parameters);
      await updateActiveTabBadge();

      return alias;
    }

    case "listDomains":
      return listDomains();

    case "defaultDestination":
      return getDefaultDestination();
  }
}

async function updateActiveTabBadge(): Promise<void> {
  const [activeTab] = await browser.tabs.query({
    active: true,
    currentWindow: true,
  });
  if (activeTab) {
    await updateBadge(activeTab);
  }
}

async function updateBadge(tab: browser.tabs.Tab): Promise<void> {
  if (tab.id === undefined) {
    return;
  }

  let text = "";

  try {
    const url = tab.url ? new URL(tab.url) : undefined;
    const isWebPage = url?.protocol === "https:" || url?.protocol === "http:";
    const { loggedIn } = await session();

    if (url && isWebPage && loggedIn) {
      const enabledAliases = await listAliases(url.hostname, "enabled");
      text = enabledAliases.length > 0 ? String(enabledAliases.length) : "";
    }
  } catch {}

  try {
    const currentTab = await browser.tabs.get(tab.id);
    if (currentTab.url === tab.url) {
      await browser.action.setBadgeText({ text, tabId: tab.id });
    }
  } catch {}
}
