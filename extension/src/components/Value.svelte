<script lang="ts">
  import IconButton from "./IconButton.svelte";
  import CopyIcon from "@lucide/svelte/icons/copy";

  type Props = {
    value: string;
    copyLabel: string;
    onCopy: () => Promise<boolean | undefined>;
  };

  let { value, copyLabel, onCopy }: Props = $props();
</script>

<div class="flex items-center justify-between gap-3">
  <p class="min-w-0 truncate text-sm select-none" title={value}>{value}</p>
  <IconButton label={copyLabel} icon={CopyIcon} onclick={onCopy} />
</div>
