<script lang="ts">
  import externalLinkIcon from "@iconify-icons/lucide/external-link";
  import settingsIcon from "@iconify-icons/lucide/settings";
  import { onMount } from "svelte";

  import IconButton from "./components/IconButton.svelte";
  import AliasList from "./views/AliasList.svelte";
  import CreateAlias from "./views/CreateAlias.svelte";
  import Settings from "./views/Settings.svelte";
  import Setup from "./views/Setup.svelte";
  import type {
    Alias,
    CreateAliasParameters,
    Message,
    Reply,
    Session,
  } from "./lib/messages";

  type View = "list" | "create" | "settings";

  const redirectUrl = browser.identity.getRedirectURL();

  let session = $state<Session>();
  let serverUrl = $state("");
  let view = $state<View>("list");
  let tabId = $state<number>();
  let tabSite = $state("");
  let aliases = $state<Alias[]>([]);
  let domains = $state<string[]>([]);
  let defaultDestination = $state("");
  let form = $state<CreateAliasParameters>({
    site: "",
    domain: "",
    mode: "site",
    destination: "",
    note: "",
  });
  let error = $state("");
  let busy = $state(false);

  const homeView = $derived<View>(aliases.length > 0 ? "list" : "create");
  const issuer = $derived(session?.issuer ?? "");
  const title = $derived(
    session?.loggedIn
      ? {
          list: "Aliases",
          create: "New alias",
          settings: "Settings",
        }[view]
      : "Purelymask",
  );

  onMount(() => run(load));

  async function load() {
    session = await send<Session>({ type: "session" });
    serverUrl = session.serverUrl;
    if (!session.loggedIn) {
      return;
    }

    const [activeTab] = await browser.tabs.query({
      active: true,
      currentWindow: true,
    });
    tabId = activeTab?.id;

    const url = activeTab?.url ? new URL(activeTab.url) : undefined;
    const isWebPage = url?.protocol === "https:" || url?.protocol === "http:";
    tabSite = url && isWebPage ? url.hostname : "";

    const [siteAliases, approvedDomains, destination] = await Promise.all([
      tabSite
        ? send<Alias[]>({ type: "listAliases", site: tabSite })
        : Promise.resolve([]),
      send<string[]>({ type: "listDomains" }),
      send<string>({ type: "defaultDestination" }),
    ]);

    aliases = siteAliases.filter((alias) => alias.state !== "deleted");
    domains = approvedDomains;
    defaultDestination = destination;
    form.site = tabSite;
    form.mode = tabSite ? "site" : "random";
    view = homeView;
  }

  async function connect() {
    const granted = await browser.permissions.request({
      origins: [`${new URL(serverUrl).origin}/*`],
    });
    if (!granted) {
      throw new Error("Permission to reach the server was refused");
    }

    session = await send<Session>({ type: "connect", serverUrl });
  }

  async function login() {
    // The request must come first: after an await, Firefox no longer sees the click
    const granted = await browser.permissions.request({
      origins: [`${new URL(issuer).origin}/*`],
    });
    if (!granted) {
      throw new Error("Permission to reach the identity provider was refused");
    }

    await send({ type: "login" });
    await load();
  }

  async function logout() {
    await send({ type: "logout" });

    aliases = [];
    await load();
  }

  async function createAlias() {
    const alias = await send<Alias>({
      type: "createAlias",
      parameters: $state.snapshot(form),
    });
    const isFilled = await fill(alias.address);

    form.destination = "";
    form.note = "";
    await load();

    if (!isFilled) {
      await copy(alias.address);
    }
  }

  async function copy(text: string) {
    await navigator.clipboard.writeText(text);

    return true;
  }

  async function fillAlias(address: string) {
    const isFilled = await fill(address);
    if (!isFilled) {
      throw new Error("No text field is focused");
    }

    return true;
  }

  async function fill(address: string): Promise<boolean> {
    if (tabId === undefined || !tabSite) {
      return false;
    }

    try {
      const [injection] = await browser.scripting.executeScript({
        target: { tabId },
        func: fillFocusedField,
        args: [address],
      });

      return injection?.result === true;
    } catch {
      return false;
    }
  }

  // Runs inside the page, so it cannot use anything from this file
  function fillFocusedField(address: string): boolean {
    const textInputTypes = ["text", "email", "search", "url"];

    const field = document.activeElement;
    const isTextField =
      field instanceof HTMLTextAreaElement ||
      (field instanceof HTMLInputElement &&
        textInputTypes.includes(field.type));
    if (!isTextField || field.disabled || field.readOnly) {
      return false;
    }

    // Set the value the way the browser does, so frameworks that watch the field see it
    const prototype =
      field instanceof HTMLInputElement
        ? HTMLInputElement.prototype
        : HTMLTextAreaElement.prototype;
    Object.getOwnPropertyDescriptor(prototype, "value")?.set?.call(
      field,
      address,
    );

    field.dispatchEvent(new Event("input", { bubbles: true }));
    field.dispatchEvent(new Event("change", { bubbles: true }));

    return true;
  }

  async function run<Result>(
    action: () => Promise<Result>,
  ): Promise<Result | undefined> {
    busy = true;
    error = "";

    try {
      return await action();
    } catch (failure) {
      error = failure instanceof Error ? failure.message : String(failure);

      if (session?.loggedIn) {
        session = await send<Session>({ type: "session" }).catch(() => session);
      }

      return undefined;
    } finally {
      busy = false;
    }
  }

  async function send<Value>(request: Message): Promise<Value> {
    const reply = (await browser.runtime.sendMessage(request)) as Reply<Value>;
    if (!reply.ok) {
      throw new Error(reply.error);
    }

    return reply.value;
  }
</script>

<main class="w-96 space-y-4 p-4">
  <header
    class="flex items-center justify-between gap-3 border-b border-neutral-200 pb-3 dark:border-neutral-700"
  >
    <h1 class="truncate text-lg font-semibold">{title}</h1>

    {#if session?.loggedIn}
      <div class="flex shrink-0 items-center gap-3">
        {#if view !== "settings"}
          <IconButton
            label="Settings"
            icon={settingsIcon}
            onclick={() => (view = "settings")}
          />
        {/if}

        <IconButton
          class="-translate-y-px"
          label="Open the dashboard"
          icon={externalLinkIcon}
          href="{session.serverUrl}/dashboard"
        />
      </div>
    {/if}
  </header>

  {#if !session}
    <p class="text-sm">Loading</p>
  {:else if !session.loggedIn}
    <Setup
      bind:serverUrl
      {issuer}
      {redirectUrl}
      {busy}
      onConnect={() => run(connect)}
      onLogin={() => run(login)}
      onChangeServer={() =>
        (session = { serverUrl, issuer: "", loggedIn: false })}
      onCopy={(text) => run(() => copy(text))}
    />
  {:else if view === "settings"}
    <Settings
      serverUrl={session.serverUrl}
      {redirectUrl}
      {busy}
      onLogout={() => run(logout)}
      onBack={() => (view = homeView)}
      onCopy={(text) => run(() => copy(text))}
    />
  {:else if view === "create"}
    <CreateAlias
      bind:form
      {domains}
      {defaultDestination}
      {busy}
      canCancel={aliases.length > 0}
      onCreate={() => run(createAlias)}
      onCancel={() => (view = "list")}
    />
  {:else}
    <AliasList
      {aliases}
      {busy}
      onCopy={(address) => run(() => copy(address))}
      onFill={(address) => run(() => fillAlias(address))}
      onNew={() => (view = "create")}
    />
  {/if}

  {#if error}
    <p class="text-sm wrap-break-word text-red-600 dark:text-red-400">
      {error}
    </p>
  {/if}
</main>
