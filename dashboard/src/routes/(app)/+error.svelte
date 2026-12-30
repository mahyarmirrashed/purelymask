<script lang="ts">
  import { Button } from "#lib/components/ui/button/index.js";
  import { resolve } from "$app/paths";
  import { page } from "$app/state";
</script>

<svelte:head>
  <title>Error | Purelymask</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-lg flex-col gap-6">
  <h1 class="text-xl font-semibold first-letter:uppercase">
    {page.error?.message}
  </h1>
  <hr />
  <Button class="w-full" href={resolve("/(app)")}>Go home</Button>
</div>
