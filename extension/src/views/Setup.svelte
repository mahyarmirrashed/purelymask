<script lang="ts">
  import Actions from "../components/Actions.svelte";
  import Button from "../components/Button.svelte";
  import Hint from "../components/Hint.svelte";
  import Label from "../components/Label.svelte";
  import Value from "../components/Value.svelte";

  type Props = {
    serverUrl: string;
    issuer: string;
    redirectUrl: string;
    busy: boolean;
    onConnect: () => void;
    onLogin: () => void;
    onChangeServer: () => void;
    onCopy: (text: string) => Promise<boolean | undefined>;
  };

  let {
    serverUrl = $bindable(),
    issuer,
    redirectUrl,
    busy,
    onConnect,
    onLogin,
    onChangeServer,
    onCopy,
  }: Props = $props();
</script>

{#if !issuer}
  <form
    class="space-y-4"
    onsubmit={(event) => {
      event.preventDefault();
      onConnect();
    }}
  >
    <div>
      <Label for="server-url">Server URL</Label>
      <input
        id="server-url"
        class="field"
        type="url"
        required
        placeholder="https://purelymask.example.com"
        bind:value={serverUrl}
      />
    </div>

    <Actions>
      <Button disabled={busy}>Connect</Button>
    </Actions>
  </form>
{:else}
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
      <Hint class="mt-1">
        Add this to the client at your identity provider, then log in.
      </Hint>
    </div>

    <Actions>
      <Button variant="secondary" disabled={busy} onclick={onChangeServer}>
        Change server
      </Button>
      <Button disabled={busy} onclick={onLogin}>Log in</Button>
    </Actions>
  </div>
{/if}
