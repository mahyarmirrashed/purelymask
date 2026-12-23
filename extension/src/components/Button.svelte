<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";

  type Props = HTMLButtonAttributes & {
    variant?: "primary" | "secondary";
    children: Snippet;
  };

  let { variant = "primary", children, ...attributes }: Props = $props();
</script>

<button
  class="cursor-pointer rounded-md text-sm hover:opacity-90 disabled:opacity-50 {variant ===
  'primary'
    ? 'bg-brand px-4 py-1.5 font-medium text-white'
    : 'border border-neutral-300 px-3 py-1 hover:bg-neutral-100 dark:border-neutral-600 dark:hover:bg-neutral-800'}"
  {...attributes}
>
  {@render children()}
</button>
