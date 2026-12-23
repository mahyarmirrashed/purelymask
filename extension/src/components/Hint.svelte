<script lang="ts">
  import type { Snippet } from "svelte";

  let {
    class: className = "",
    title,
    children,
  }: { class?: string; title?: string; children: Snippet } = $props();
</script>

<p class="text-xs text-neutral-500 dark:text-neutral-400 {className}" {title}>
  {@render children()}
</p>
