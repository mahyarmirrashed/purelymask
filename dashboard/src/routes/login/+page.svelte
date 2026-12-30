<script lang="ts">
  import { Action } from "#lib/action.svelte.js";
  import { startLogin } from "#lib/auth.js";
  import { Header } from "#lib/components/blocks/header/index.js";
  import { Button } from "#lib/components/ui/button/index.js";

  const action = new Action();
</script>

<svelte:head>
  <title>Log in | Purelymask</title>
</svelte:head>

<Header />

<main class="mx-auto flex w-full max-w-lg flex-col gap-6 p-6">
  <h1 class="text-xl font-semibold">Log in</h1>
  <hr />
  <Button
    class="w-full"
    disabled={action.busy}
    onclick={() => action.run(startLogin)}
  >
    Log in
  </Button>
  {#if action.error}
    <p class="text-xs text-destructive">{action.error}</p>
  {/if}
</main>
