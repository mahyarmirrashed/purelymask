<script lang="ts">
  import { Action } from "#lib/action.svelte.js";
  import { disableUser, enableUser } from "#lib/api.js";
  import { Badge } from "#lib/components/ui/badge/index.js";
  import { Button } from "#lib/components/ui/button/index.js";
  import * as Table from "#lib/components/ui/table/index.js";
  import { Timed } from "#lib/timed.svelte.js";
  import type { User } from "#lib/types.js";
  import type { PageProps } from "./$types";
  import CheckIcon from "@lucide/svelte/icons/check";
  import CopyIcon from "@lucide/svelte/icons/copy";
  import PowerIcon from "@lucide/svelte/icons/power";
  import PowerOffIcon from "@lucide/svelte/icons/power-off";
  import { toast } from "svelte-sonner";

  const copiedMilliseconds = 1500;
  const confirmingMilliseconds = 3000;

  let { data }: PageProps = $props();

  const action = new Action();
  const copied = new Timed<number>(copiedMilliseconds);
  const confirming = new Timed<number>(confirmingMilliseconds);

  function copy(user: User) {
    return action.run(async () => {
      await navigator.clipboard.writeText(user.username);

      copied.set(user.id);
      toast.success("Username copied");
    });
  }

  function disable(user: User) {
    if (confirming.value !== user.id) {
      confirming.set(user.id);
      return;
    }

    confirming.clear();
    return action.change(
      () => disableUser(user.id),
      `Disabled ${nameOf(user)}`,
    );
  }

  function nameOf(user: User) {
    return user.username || `user ${user.id}`;
  }
</script>

<svelte:head>
  <title>Users | Purelymask</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-lg flex-col gap-6">
  {#if action.error}
    <p class="text-xs text-destructive">{action.error}</p>
  {/if}

  <Table.Root>
    <Table.Header>
      <Table.Row>
        <Table.Head>User</Table.Head>
        <Table.Head>Role</Table.Head>
        <Table.Head>State</Table.Head>
        <Table.Head></Table.Head>
      </Table.Row>
    </Table.Header>
    <Table.Body>
      {#each data.users as user (user.id)}
        <Table.Row>
          <Table.Cell>{nameOf(user)}</Table.Cell>
          <Table.Cell>{user.role}</Table.Cell>
          <Table.Cell>
            {#if user.state === "enabled"}
              <Badge class="bg-green-900 text-green-100">
                {user.state}
              </Badge>
            {:else}
              <Badge class="bg-red-900 text-red-100">
                {user.state}
              </Badge>
            {/if}
          </Table.Cell>
          <Table.Cell class="py-0">
            <div class="flex items-center justify-end gap-1">
              {#if user.username}
                <Button
                  variant="ghost"
                  size="icon-sm"
                  title="Copy"
                  aria-label="Copy {user.username}"
                  onclick={() => copy(user)}
                >
                  {#if copied.value === user.id}
                    <CheckIcon />
                  {:else}
                    <CopyIcon />
                  {/if}
                </Button>
              {/if}
              {#if user.role !== "admin"}
                {#if user.state === "enabled"}
                  <Button
                    variant={confirming.value === user.id
                      ? "destructive"
                      : "ghost"}
                    size="icon-sm"
                    title="Disable"
                    aria-label="Disable {nameOf(user)}"
                    disabled={action.busy}
                    onclick={() => disable(user)}
                  >
                    <PowerOffIcon />
                  </Button>
                {:else}
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    title="Enable"
                    aria-label="Enable {nameOf(user)}"
                    disabled={action.busy}
                    onclick={() =>
                      action.change(
                        () => enableUser(user.id),
                        `Enabled ${nameOf(user)}`,
                      )}
                  >
                    <PowerIcon />
                  </Button>
                {/if}
              {/if}
            </div>
          </Table.Cell>
        </Table.Row>
      {/each}
    </Table.Body>
  </Table.Root>
</div>
