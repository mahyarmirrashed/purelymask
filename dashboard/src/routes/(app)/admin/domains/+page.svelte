<script lang="ts">
  import { Action } from "#lib/action.svelte.js";
  import { approveDomain, unapproveDomain } from "#lib/api.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import { Label } from "#lib/components/ui/label/index.js";
  import * as NativeSelect from "#lib/components/ui/native-select/index.js";
  import * as Table from "#lib/components/ui/table/index.js";
  import { Timed } from "#lib/timed.svelte.js";
  import type { PageProps } from "./$types";
  import Trash2Icon from "@lucide/svelte/icons/trash-2";

  const confirmingMilliseconds = 3000;

  let { data }: PageProps = $props();

  const action = new Action();
  const confirming = new Timed<string>(confirmingMilliseconds);
  let name = $state("");

  function approve() {
    return action.change(async () => {
      await approveDomain(name);

      name = "";
    }, `Approved ${name}`);
  }

  function unapprove(domain: string) {
    if (confirming.value !== domain) {
      confirming.set(domain);
      return;
    }

    confirming.clear();
    return action.change(() => unapproveDomain(domain), `Unapproved ${domain}`);
  }
</script>

<svelte:head>
  <title>Domains | Purelymask</title>
</svelte:head>

<h1 class="text-xl font-semibold">Domains</h1>

<form
  class="flex flex-col gap-4"
  onsubmit={(event) => {
    event.preventDefault();
    approve();
  }}
>
  <div class="flex flex-col gap-1">
    <Label for="domain-name" class="mb-2">Approve a domain</Label>
    <NativeSelect.Root id="domain-name" class="max-w-xs" bind:value={name}>
      <NativeSelect.Option value="">
        {data.unapprovedDomains.length > 0
          ? "Select a domain"
          : "No domains to approve"}
      </NativeSelect.Option>
      {#each data.unapprovedDomains as domain (domain)}
        <NativeSelect.Option value={domain}>{domain}</NativeSelect.Option>
      {/each}
    </NativeSelect.Root>
    <p class="pl-px text-sm text-muted-foreground">
      Users can create aliases on approved domains only.
    </p>
  </div>
  {#if action.error}
    <p class="text-xs text-destructive">{action.error}</p>
  {/if}
  <div>
    <Button type="submit" class="px-6" disabled={action.busy || name === ""}>
      Approve
    </Button>
  </div>
</form>

<Table.Root>
  <Table.Header>
    <Table.Row>
      <Table.Head>Approved domains</Table.Head>
      <Table.Head></Table.Head>
    </Table.Row>
  </Table.Header>
  <Table.Body>
    {#each data.approvedDomains as domain (domain)}
      <Table.Row>
        <Table.Cell>{domain}</Table.Cell>
        <Table.Cell class="text-right">
          <Button
            variant={confirming.value === domain ? "destructive" : "ghost"}
            size="icon-sm"
            title="Unapprove"
            aria-label="Unapprove {domain}"
            disabled={action.busy}
            onclick={() => unapprove(domain)}
          >
            <Trash2Icon />
          </Button>
        </Table.Cell>
      </Table.Row>
    {:else}
      <Table.Row>
        <Table.Cell colspan={2} class="text-center text-muted-foreground">
          No approved domains yet.
        </Table.Cell>
      </Table.Row>
    {/each}
  </Table.Body>
</Table.Root>
