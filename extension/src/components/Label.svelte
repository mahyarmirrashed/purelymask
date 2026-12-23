<script lang="ts">
  import type { Snippet } from "svelte";

  let { for: htmlFor, children }: { for?: string; children: Snippet } =
    $props();

  const classes =
    "block text-xs font-medium text-neutral-500 dark:text-neutral-400";
</script>

{#if htmlFor}
  <label class="mb-2 {classes}" for={htmlFor}>{@render children()}</label>
{:else}
  <p class="mb-1 {classes}">{@render children()}</p>
{/if}
