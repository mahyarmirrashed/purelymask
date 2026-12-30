<script lang="ts">
  import { Action } from "#lib/action.svelte.js";
  import { finishLogin } from "#lib/auth.js";
  import { Header } from "#lib/components/blocks/header/index.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import { page } from "$app/state";
  import { onMount } from "svelte";

  const action = new Action();

  onMount(() =>
    action.run(async () => {
      await finishLogin(new URLSearchParams(page.url.search));
      await goto(resolve("/(app)"), {
        replaceState: true,
        refreshAll: true,
      });
    }),
  );
</script>

<Header />

<main class="mx-auto flex w-full max-w-lg flex-col gap-6 p-6">
  {#if action.error}
    <h1 class="text-xl font-semibold">Login failed</h1>
    <hr />
    <p class="text-xs text-destructive">{action.error}</p>
    <Button class="w-full" href={resolve("/login")}>Try again</Button>
  {:else}
    <p class="text-sm text-muted-foreground">Logging in…</p>
  {/if}
</main>
