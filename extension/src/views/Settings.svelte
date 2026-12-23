<script lang="ts">
  import Actions from "../components/Actions.svelte";
  import Button from "../components/Button.svelte";
  import Label from "../components/Label.svelte";
  import Value from "../components/Value.svelte";

  type Props = {
    serverUrl: string;
    redirectUrl: string;
    busy: boolean;
    onLogout: () => void;
    onBack: () => void;
    onCopy: (text: string) => Promise<boolean | undefined>;
  };

  let { serverUrl, redirectUrl, busy, onLogout, onBack, onCopy }: Props =
    $props();
</script>

<div class="space-y-4">
  <div>
    <Label>Server</Label>
    <Value
      value={serverUrl}
      copyLabel="Copy server URL"
      onCopy={() => onCopy(serverUrl)}
    />
  </div>

  <div>
    <Label>Callback URL</Label>
    <Value
      value={redirectUrl}
      copyLabel="Copy callback URL"
      onCopy={() => onCopy(redirectUrl)}
    />
  </div>

  <Actions>
    <Button variant="secondary" disabled={busy} onclick={onBack}>Back</Button>
    <Button disabled={busy} onclick={onLogout}>Log out</Button>
  </Actions>
</div>
