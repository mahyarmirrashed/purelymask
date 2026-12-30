<script lang="ts">
  import { Action } from "#lib/action.svelte.js";
  import { updateDefaultDestination } from "#lib/api.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import { Input } from "#lib/components/ui/input/index.js";
  import { Label } from "#lib/components/ui/label/index.js";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const action = new Action();
  let defaultDestination = $derived(data.me.defaultDestination);

  function save() {
    return action.change(
      () => updateDefaultDestination(defaultDestination),
      "Settings saved",
    );
  }
</script>

<svelte:head>
  <title>Settings | Purelymask</title>
</svelte:head>

<h1 class="text-xl font-semibold">Settings</h1>

<form
  class="flex flex-col gap-4"
  onsubmit={(event) => {
    event.preventDefault();
    save();
  }}
>
  <div class="flex flex-col gap-1">
    <Label for="default-destination" class="mb-2">Default destination</Label>
    <Input
      id="default-destination"
      class="max-w-xs"
      type="email"
      placeholder="you@example.com"
      bind:value={defaultDestination}
    />
    <p class="pl-px text-sm text-muted-foreground">
      Used for new aliases. Existing aliases are not changed.
    </p>
  </div>
  {#if action.error}
    <p class="text-xs text-destructive">{action.error}</p>
  {/if}
  <div>
    <Button type="submit" class="px-6" disabled={action.busy}>Save</Button>
  </div>
</form>
