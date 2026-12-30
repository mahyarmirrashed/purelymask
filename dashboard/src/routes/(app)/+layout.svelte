<script lang="ts">
  import { logout } from "#lib/auth.js";
  import { Header } from "#lib/components/blocks/header/index.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import { page } from "$app/state";
  import type { LayoutProps } from "./$types";

  const userLinks = [
    { href: "/(app)", label: "Aliases" },
    { href: "/(app)/settings", label: "Settings" },
  ] as const;
  const adminLinks = [
    { href: "/(app)/admin/aliases", label: "All aliases" },
    { href: "/(app)/admin/domains", label: "Domains" },
    { href: "/(app)/admin/users", label: "Users" },
  ] as const;

  let { data, children }: LayoutProps = $props();

  const isAdmin = $derived(data.me.role === "admin");
  const links = $derived(isAdmin ? adminLinks : userLinks);

  async function logOut() {
    logout();
    await goto(resolve("/login"));
  }
</script>

<div class="flex h-dvh flex-col">
  <Header>
    <nav class="ml-auto flex items-center gap-2">
      {#if !isAdmin}
        <Button href={resolve("/(app)/new")} size="sm">New alias</Button>
      {/if}
      {#each links as link (link.href)}
        <Button
          href={resolve(link.href)}
          variant={page.url.pathname === resolve(link.href)
            ? "secondary"
            : "ghost"}
          size="sm"
        >
          {link.label}
        </Button>
      {/each}
      <Button variant="ghost" size="sm" onclick={logOut}>Log out</Button>
    </nav>
  </Header>

  <div class="flex-1 overflow-y-auto">
    <main class="mx-auto flex max-w-5xl flex-col gap-6 p-6">
      {@render children()}
    </main>
  </div>
</div>
