<script lang="ts">
  import type { Snippet } from "svelte";

  let { children }: { children: Snippet } = $props();
</script>

<div
  class="flex justify-end gap-2 border-t border-neutral-200 pt-3 dark:border-neutral-700"
>
  {@render children()}
</div>
