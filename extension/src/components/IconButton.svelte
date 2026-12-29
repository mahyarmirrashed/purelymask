<script lang="ts">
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

  let isDone = $state(false);
  let doneTimeout: ReturnType<typeof setTimeout>;

  const ShownIcon = $derived(isDone ? CheckIcon : Icon);

  const classes =
    "text-brand dark:text-brand-light cursor-pointer hover:opacity-70 disabled:opacity-50";

  async function handleClick() {
    const result = await onclick?.();
    if (result === true) {
      isDone = true;
      clearTimeout(doneTimeout);
      doneTimeout = setTimeout(() => (isDone = false), 1000);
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
