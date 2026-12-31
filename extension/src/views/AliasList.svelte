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

  const isEnabled = (alias: Alias) => alias.state === "enabled";

  const sortedAliases = $derived(
    aliases.toSorted(
      (first, second) => Number(isEnabled(second)) - Number(isEnabled(first)),
    ),
  );
</script>

<div class="space-y-4">
  <ul class="divide-y divide-neutral-200 dark:divide-neutral-700">
    {#each sortedAliases as alias (alias.id)}
      <li class="flex items-center justify-between gap-3 py-2 select-none">
        <div class={["min-w-0", !isEnabled(alias) && "opacity-50"]}>
          <p class="truncate text-sm font-medium" title={alias.address}>
            {alias.address}
          </p>
          {#if alias.note}
            <Hint
              class="truncate border-l-2 border-brand pl-1.5 dark:border-brand-light"
              title={alias.note}
            >
              {alias.note}
            </Hint>
          {/if}
        </div>

        <div class="flex shrink-0 gap-3">
          <IconButton
            label="Copy address"
            icon={CopyIcon}
            disabled={busy || !isEnabled(alias)}
            onclick={() => onCopy(alias.address)}
          />
          <IconButton
            label="Fill into the page"
            icon={TextCursorInputIcon}
            disabled={busy || !isEnabled(alias)}
            onclick={() => onFill(alias.address)}
          />
        </div>
      </li>
    {/each}
  </ul>

  <Actions>
    <Button disabled={busy} onclick={onNew}>+ New</Button>
  </Actions>
</div>
