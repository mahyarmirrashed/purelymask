<script lang="ts">
  import { Timed } from "../lib/timed.svelte";
  import type { LucideIcon } from "@lucide/svelte";
  import CheckIcon from "@lucide/svelte/icons/check";

  type Props = {
    label: string;
    icon: LucideIcon;
    href?: string;
    disabled?: boolean;
    onclick?: () => unknown;
    class?: string;
  };

  let {
    label,
    icon: Icon,
    href,
    disabled = false,
    onclick,
    class: className = "",
  }: Props = $props();

  const doneMilliseconds = 1500;
  const done = new Timed<boolean>(doneMilliseconds);

  const ShownIcon = $derived(done.value ? CheckIcon : Icon);

  const classes =
    "text-brand dark:text-brand-light cursor-pointer hover:opacity-70 disabled:cursor-not-allowed disabled:opacity-50";

  async function handleClick() {
    const result = await onclick?.();
    if (result === true) {
      done.set(true);
    }
  }
</script>

{#if href}
  <a
    class="{classes} {className}"
    aria-label={label}
    title={label}
    {href}
    target="_blank"
    rel="noreferrer"
  >
    <Icon class="size-5" />
  </a>
{:else}
  <button
    type="button"
    class="{classes} {className}"
    aria-label={label}
    title={label}
    {disabled}
    onclick={handleClick}
  >
    <ShownIcon class="size-5" />
  </button>
{/if}
