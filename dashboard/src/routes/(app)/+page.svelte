<script lang="ts">
  import { Action } from "#lib/action.svelte.js";
  import { deleteAlias, disableAlias, enableAlias } from "#lib/api.js";
  import { Badge } from "#lib/components/ui/badge/index.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import * as Table from "#lib/components/ui/table/index.js";
  import { Timed } from "#lib/timed.svelte.js";
  import { resolve } from "$app/paths";
  import type { PageProps } from "./$types";
  import CheckIcon from "@lucide/svelte/icons/check";
  import CopyIcon from "@lucide/svelte/icons/copy";
  import PencilIcon from "@lucide/svelte/icons/pencil";
  import PowerIcon from "@lucide/svelte/icons/power";
  import PowerOffIcon from "@lucide/svelte/icons/power-off";
  import Trash2Icon from "@lucide/svelte/icons/trash-2";
  import { toast } from "svelte-sonner";

  const copiedMilliseconds = 1500;
  const confirmingMilliseconds = 3000;

  let { data }: PageProps = $props();

  const action = new Action();
  const copied = new Timed<number>(copiedMilliseconds);
  const confirming = new Timed<number>(confirmingMilliseconds);

  function copy(id: number, address: string) {
    return action.run(async () => {
      await navigator.clipboard.writeText(address);

      copied.set(id);
      toast.success("Address copied");
    });
  }

  function remove(id: number, site: string) {
    if (confirming.value !== id) {
      confirming.set(id);
      return;
    }

    confirming.clear();
    return action.change(
      () => deleteAlias(id),
      withSite("Alias deleted", site),
    );
  }

  function withSite(message: string, site: string) {
    return site ? `${message} for ${site}` : message;
  }
</script>

<svelte:head>
  <title>Purelymask</title>
</svelte:head>

{#if action.error}
  <p class="text-xs text-destructive">{action.error}</p>
{/if}

<Table.Root>
  <Table.Header>
    <Table.Row>
      <Table.Head>Address</Table.Head>
      <Table.Head>Site</Table.Head>
      <Table.Head>Note</Table.Head>
      <Table.Head>Destination</Table.Head>
      <Table.Head>State</Table.Head>
      <Table.Head></Table.Head>
    </Table.Row>
  </Table.Header>
  <Table.Body>
    {#each data.aliases as alias (alias.id)}
      <Table.Row>
        <Table.Cell>{alias.address}</Table.Cell>
        <Table.Cell>{alias.site}</Table.Cell>
        <Table.Cell>{alias.note}</Table.Cell>
        <Table.Cell>{alias.destination}</Table.Cell>
        <Table.Cell>
          {#if alias.state === "enabled"}
            <Badge class="bg-green-900 text-green-100">
              {alias.state}
            </Badge>
          {:else if alias.state === "disabled"}
            <Badge class="bg-red-900 text-red-100">
              {alias.state}
            </Badge>
          {:else if alias.state === "pending"}
            <Badge class="bg-yellow-900 text-yellow-100">
              {alias.state}
            </Badge>
          {:else}
            <Badge class="bg-neutral-700 text-neutral-100">
              {alias.state}
            </Badge>
          {/if}
        </Table.Cell>
        <Table.Cell class="py-0">
          <div class="flex items-center justify-end gap-1">
            <Button
              variant="ghost"
              size="icon-sm"
              title="Copy"
              aria-label="Copy {alias.address}"
              onclick={() => copy(alias.id, alias.address)}
            >
              {#if copied.value === alias.id}
                <CheckIcon />
              {:else}
                <CopyIcon />
              {/if}
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              title="Edit"
              aria-label="Edit {alias.address}"
              href={resolve("/(app)/edit/[id]", { id: String(alias.id) })}
            >
              <PencilIcon />
            </Button>
            {#if alias.state === "enabled"}
              <Button
                variant="ghost"
                size="icon-sm"
                title="Disable"
                aria-label="Disable {alias.address}"
                disabled={action.busy}
                onclick={() =>
                  action.change(
                    () => disableAlias(alias.id),
                    withSite("Alias disabled", alias.site),
                  )}
              >
                <PowerOffIcon />
              </Button>
            {:else if alias.state === "disabled"}
              <Button
                variant="ghost"
                size="icon-sm"
                title="Enable"
                aria-label="Enable {alias.address}"
                disabled={action.busy}
                onclick={() =>
                  action.change(
                    () => enableAlias(alias.id),
                    withSite("Alias enabled", alias.site),
                  )}
              >
                <PowerIcon />
              </Button>
            {/if}
            {#if alias.state === "enabled" || alias.state === "disabled"}
              <Button
                variant={confirming.value === alias.id
                  ? "destructive"
                  : "ghost"}
                size="icon-sm"
                title="Delete"
                aria-label="Delete {alias.address}"
                disabled={action.busy}
                onclick={() => remove(alias.id, alias.site)}
              >
                <Trash2Icon />
              </Button>
            {/if}
          </div>
        </Table.Cell>
      </Table.Row>
    {:else}
      <Table.Row>
        <Table.Cell colspan={6} class="text-center text-muted-foreground">
          No aliases yet.
        </Table.Cell>
      </Table.Row>
    {/each}
  </Table.Body>
</Table.Root>
