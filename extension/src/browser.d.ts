declare namespace browser {
  namespace action {
    function setBadgeText(details: {
      text: string;
      tabId?: number;
    }): Promise<void>;
  }

  namespace identity {
    function getRedirectURL(): string;
    function launchWebAuthFlow(details: {
      url: string;
      interactive: boolean;
    }): Promise<string>;
  }

  namespace permissions {
    function request(permissions: { origins: string[] }): Promise<boolean>;
  }

  namespace runtime {
    const onInstalled: {
      addListener(listener: () => void): void;
    };
    const onMessage: {
      addListener(
        listener: (
          message: unknown,
          sender: unknown,
          sendResponse: (response: unknown) => void,
        ) => boolean,
      ): void;
    };
    const onStartup: {
      addListener(listener: () => void): void;
    };

    function sendMessage(message: unknown): Promise<unknown>;
  }

  namespace scripting {
    function executeScript<Result>(details: {
      target: { tabId: number };
      func: (...args: never[]) => Result;
      args?: unknown[];
    }): Promise<{ result?: Result }[]>;
  }

  namespace storage {
    const local: {
      get(key: string): Promise<Record<string, unknown>>;
      set(items: Record<string, unknown>): Promise<void>;
    };
  }

  namespace tabs {
    interface Tab {
      id?: number;
      url?: string;
    }

    const onActivated: {
      addListener(listener: (activeInfo: { tabId: number }) => void): void;
    };
    const onUpdated: {
      addListener(
        listener: (
          tabId: number,
          changeInfo: { url?: string; status?: string },
          tab: Tab,
        ) => void,
      ): void;
    };

    function get(tabId: number): Promise<Tab>;
    function query(queryInfo: {
      active: boolean;
      currentWindow: boolean;
    }): Promise<Tab[]>;
  }
}

declare const chrome: typeof browser;
