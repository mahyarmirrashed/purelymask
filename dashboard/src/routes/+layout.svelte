<script lang="ts">
  import { Toaster } from "#lib/components/ui/sonner/index.js";
  import type { LayoutProps } from "./$types";
  import "./layout.css";

  let { children }: LayoutProps = $props();
</script>

<svelte:head>
  <title>Purelymask</title>
</svelte:head>

<Toaster />

{@render children()}
