<script lang="ts">
  import copyIcon from "@iconify-icons/lucide/copy";

  import IconButton from "./IconButton.svelte";

  type Props = {
    value: string;
    copyLabel: string;
    onCopy: () => Promise<boolean | undefined>;
  };

  let { value, copyLabel, onCopy }: Props = $props();
</script>

<div class="flex items-center justify-between gap-3">
  <p class="min-w-0 truncate text-sm select-none" title={value}>{value}</p>
  <IconButton label={copyLabel} icon={copyIcon} onclick={onCopy} />
</div>
