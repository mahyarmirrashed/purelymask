<script lang="ts">
  import { logout } from "#lib/auth.js";
  import { Header } from "#lib/components/blocks/header/index.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import { page } from "$app/state";

  async function logOut() {
    logout();
    await goto(resolve("/login"));
  }
</script>

<svelte:head>
  <title>Error | Purelymask</title>
</svelte:head>

<Header />

<main class="mx-auto flex w-full max-w-lg flex-col gap-6 p-6">
  <h1 class="text-xl font-semibold first-letter:uppercase">
    {page.error?.message}
  </h1>
  <hr />
  <Button class="w-full" onclick={logOut}>Log out</Button>
</main>
