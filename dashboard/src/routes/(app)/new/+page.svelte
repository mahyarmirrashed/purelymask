<script lang="ts">
  import { Action } from "#lib/action.svelte.js";
  import { createAlias } from "#lib/api.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import { Input } from "#lib/components/ui/input/index.js";
  import { Label } from "#lib/components/ui/label/index.js";
  import * as NativeSelect from "#lib/components/ui/native-select/index.js";
  import { goto } from "$app/navigation";
  import { resolve } from "$app/paths";
  import type { PageProps } from "./$types";
  import { toast } from "svelte-sonner";

  let { data }: PageProps = $props();

  const action = new Action();
  let form = $state({
    domain: "",
    mode: "random",
    site: "",
    destination: "",
    note: "",
  });

  function create() {
    return action.run(async () => {
      const alias = await createAlias($state.snapshot(form));

      toast.success(
        alias.site ? `Alias created for ${alias.site}` : "Alias created",
      );
      await goto(resolve("/(app)"));
    });
  }
</script>

<svelte:head>
  <title>New alias | Purelymask</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-lg flex-col gap-6">
  <h1 class="text-xl font-semibold">New alias</h1>
  <hr />

  <form
    class="flex flex-col gap-4"
    onsubmit={(event) => {
      event.preventDefault();
      create();
    }}
  >
    <div class="flex flex-col gap-2">
      <Label for="site">Site</Label>
      <Input id="site" placeholder="example.com" bind:value={form.site} />
    </div>
    <div class="flex flex-col gap-2">
      <Label for="mode">Name style</Label>
      <NativeSelect.Root id="mode" class="w-full" bind:value={form.mode}>
        <NativeSelect.Option value="random">Random</NativeSelect.Option>
        <NativeSelect.Option value="words">Words</NativeSelect.Option>
        <NativeSelect.Option value="site">Site name</NativeSelect.Option>
      </NativeSelect.Root>
    </div>
    <div class="flex flex-col gap-2">
      <Label for="domain">Domain</Label>
      <NativeSelect.Root id="domain" class="w-full" bind:value={form.domain}>
        <NativeSelect.Option value="">Random</NativeSelect.Option>
        {#each data.domains as domain (domain)}
          <NativeSelect.Option value={domain}>{domain}</NativeSelect.Option>
        {/each}
      </NativeSelect.Root>
    </div>
    <div class="flex flex-col gap-2">
      <Label for="destination">Destination</Label>
      <Input
        id="destination"
        type="email"
        placeholder={data.me.defaultDestination || "you@example.com"}
        bind:value={form.destination}
      />
    </div>
    <div class="flex flex-col gap-2">
      <Label for="note">Note</Label>
      <Input id="note" bind:value={form.note} />
    </div>
    {#if action.error}
      <p class="text-xs text-destructive">{action.error}</p>
    {/if}
    <hr class="my-2" />
    <div class="flex justify-between">
      <Button type="submit" class="px-6" disabled={action.busy}>Create</Button>
      <Button variant="outline" class="px-6" href={resolve("/(app)")}>
        Cancel
      </Button>
    </div>
  </form>
</div>
