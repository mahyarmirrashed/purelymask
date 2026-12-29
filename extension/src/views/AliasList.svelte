<script lang="ts">
  import Actions from "../components/Actions.svelte";
  import Button from "../components/Button.svelte";
  import Hint from "../components/Hint.svelte";
  import IconButton from "../components/IconButton.svelte";
  import type { Alias } from "../lib/types";
  import CopyIcon from "@lucide/svelte/icons/copy";
  import TextCursorInputIcon from "@lucide/svelte/icons/text-cursor-input";

  type Props = {
    aliases: Alias[];
    busy: boolean;
    onCopy: (address: string) => Promise<boolean | undefined>;
    onFill: (address: string) => Promise<boolean | undefined>;
    onNew: () => void;
  };

  let { aliases, busy, onCopy, onFill, onNew }: Props = $props();
</script>

<div class="space-y-4">
  <ul class="divide-y divide-neutral-200 dark:divide-neutral-700">
    {#each aliases as alias (alias.id)}
      <li class="flex items-center justify-between gap-3 py-2 select-none">
        <div class="min-w-0">
          <p class="truncate text-sm font-medium" title={alias.address}>
            {alias.address}
          </p>
          {#if alias.note}
            <Hint class="truncate" title={alias.note}>{alias.note}</Hint>
          {/if}
          {#if alias.state !== "enabled"}
            <Hint class="capitalize">{alias.state}</Hint>
          {/if}
        </div>

        {#if alias.state === "enabled"}
          <div class="flex shrink-0 gap-3">
            <IconButton
              label="Copy address"
              icon={CopyIcon}
              disabled={busy}
              onclick={() => onCopy(alias.address)}
            />
            <IconButton
              label="Fill into the page"
              icon={TextCursorInputIcon}
              disabled={busy}
              onclick={() => onFill(alias.address)}
            />
          </div>
        {/if}
      </li>
    {/each}
  </ul>

  <Actions>
    <Button disabled={busy} onclick={onNew}>+ New</Button>
  </Actions>
</div>
