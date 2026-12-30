<script lang="ts">
  import { asset, resolve } from "$app/paths";
  import type { Snippet } from "svelte";

  let { children }: { children?: Snippet } = $props();
</script>

<header class="border-b">
  <div class="mx-auto flex max-w-5xl items-center gap-4 p-4 px-6">
    <a
      href={resolve("/(app)")}
      class="flex items-center gap-2 text-lg font-medium"
    >
      <img src={asset("favicon.svg")} alt="" class="size-7" />
      Purelymask
    </a>
    {@render children?.()}
  </div>
</header>
