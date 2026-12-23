<script lang="ts">
  import checkIcon from "@iconify-icons/lucide/check";
  import Icon, { type IconifyIcon } from "@iconify/svelte";

  type Props = {
    label: string;
    icon: IconifyIcon;
    href?: string;
    disabled?: boolean;
    onclick?: () => unknown;
    class?: string;
  };

  let {
    label,
    icon,
    href,
    disabled = false,
    onclick,
    class: className = "",
  }: Props = $props();

  let isDone = $state(false);
  let doneTimeout: ReturnType<typeof setTimeout>;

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
    <Icon {icon} class="size-5" />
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
    <Icon icon={isDone ? checkIcon : icon} class="size-5" />
  </button>
{/if}
