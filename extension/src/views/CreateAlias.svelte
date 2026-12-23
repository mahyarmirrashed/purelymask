<script lang="ts">
  import Actions from "../components/Actions.svelte";
  import Button from "../components/Button.svelte";
  import Label from "../components/Label.svelte";
  import type { CreateAliasParameters } from "../lib/messages";

  type Props = {
    form: CreateAliasParameters;
    domains: string[];
    defaultDestination: string;
    busy: boolean;
    canCancel: boolean;
    onCreate: () => void;
    onCancel: () => void;
  };

  let {
    form = $bindable(),
    domains,
    defaultDestination,
    busy,
    canCancel,
    onCreate,
    onCancel,
  }: Props = $props();
</script>

<form
  class="space-y-4"
  onsubmit={(event) => {
    event.preventDefault();
    onCreate();
  }}
>
  <div>
    <Label for="site">Site</Label>
    <input id="site" class="field" bind:value={form.site} />
  </div>

  <div>
    <Label for="domain">Domain</Label>
    <select id="domain" class="field" bind:value={form.domain}>
      <option value="">Random</option>
      {#each domains as domain (domain)}
        <option value={domain}>{domain}</option>
      {/each}
    </select>
  </div>

  <div>
    <Label for="mode">Name style</Label>
    <select id="mode" class="field" bind:value={form.mode}>
      <option value="site">Site name</option>
      <option value="random">Random</option>
      <option value="words">Words</option>
    </select>
  </div>

  <div>
    <Label for="destination">Destination</Label>
    <input
      id="destination"
      class="field"
      placeholder={defaultDestination || "No default destination set"}
      bind:value={form.destination}
    />
  </div>

  <div>
    <Label for="note">Note</Label>
    <input id="note" class="field" bind:value={form.note} />
  </div>

  <Actions>
    {#if canCancel}
      <Button
        type="button"
        variant="secondary"
        disabled={busy}
        onclick={onCancel}
      >
        Cancel
      </Button>
    {/if}
    <Button disabled={busy}>Create</Button>
  </Actions>
</form>
