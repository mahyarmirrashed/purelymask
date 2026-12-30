<script lang="ts">
  import { Badge } from "#lib/components/ui/badge/index.js";
  import * as Table from "#lib/components/ui/table/index.js";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();
</script>

<svelte:head>
  <title>All aliases | Purelymask</title>
</svelte:head>

<Table.Root>
  <Table.Header>
    <Table.Row>
      <Table.Head>Owner</Table.Head>
      <Table.Head>Address</Table.Head>
      <Table.Head>Site</Table.Head>
      <Table.Head>Note</Table.Head>
      <Table.Head>Destination</Table.Head>
      <Table.Head>State</Table.Head>
    </Table.Row>
  </Table.Header>
  <Table.Body>
    {#each data.aliases as alias (alias.id)}
      <Table.Row>
        <Table.Cell>
          {alias.ownerUsername || `user ${alias.ownerId}`}
        </Table.Cell>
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
