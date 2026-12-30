<script lang="ts">
  import { Action } from "#lib/action.svelte.js";
  import { updateAliasNote } from "#lib/api.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import { Input } from "#lib/components/ui/input/index.js";
  import { Label } from "#lib/components/ui/label/index.js";
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import type { PageProps } from "./$types";
  import { toast } from "svelte-sonner";

  let { data }: PageProps = $props();

  const action = new Action();
  let note = $derived(data.alias.note);

  function save() {
    return action.run(async () => {
      await updateAliasNote(data.alias.id, note);
      toast.success("Alias updated");
      await goto(resolve("/(app)"));
    });
  }
</script>

<svelte:head>
  <title>Edit alias | Purelymask</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-lg flex-col gap-6">
  <h1 class="text-xl font-semibold">Edit alias</h1>
  <hr />

  <form
    class="flex flex-col gap-4"
    onsubmit={(event) => {
      event.preventDefault();
      save();
    }}
  >
    <dl class="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-sm">
      <dt class="text-muted-foreground">Address</dt>
      <dd class="break-all">{data.alias.address}</dd>
      <dt class="text-muted-foreground">Destination</dt>
      <dd class="break-all">{data.alias.destination}</dd>
      {#if data.alias.site}
        <dt class="text-muted-foreground">Site</dt>
        <dd class="break-all">{data.alias.site}</dd>
      {/if}
      <dt class="text-muted-foreground">State</dt>
      <dd class="first-letter:uppercase">{data.alias.state}</dd>
    </dl>
    <div class="flex flex-col gap-2">
      <Label for="note">Note</Label>
      <Input id="note" bind:value={note} />
    </div>
    {#if action.error}
      <p class="text-xs text-destructive">{action.error}</p>
    {/if}
    <hr class="my-2" />
    <div class="flex justify-between">
      <Button type="submit" class="px-6" disabled={action.busy}>Save</Button>
      <Button variant="outline" class="px-6" href={resolve("/(app)")}>
        Cancel
      </Button>
    </div>
  </form>
</div>
