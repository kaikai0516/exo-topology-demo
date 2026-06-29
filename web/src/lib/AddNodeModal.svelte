<script lang="ts">
  import { onMount } from "svelte";

  let { onclose }: { onclose: () => void } = $props();
  let command = $state("curl -fsSL /join.sh | sudo bash");
  let copied = $state(false);

  onMount(() => {
    command = `curl -fsSL ${location.origin}/join.sh | sudo bash`;
  });

  async function copyCommand() {
    await navigator.clipboard.writeText(command);
    copied = true;
    setTimeout(() => (copied = false), 1600);
  }
</script>

<svelte:window
  onkeydown={(event) => {
    if (event.key === "Escape") onclose();
  }}
/>

<div
  class="modal-scrim"
  role="presentation"
  onclick={(event) => {
    if (event.currentTarget === event.target) onclose();
  }}
>
  <div class="join-modal" role="dialog" aria-modal="true" aria-labelledby="join-title">
    <header>
      <div>
        <span class="eyebrow">EXPAND CLUSTER</span>
        <h2 id="join-title">Add a compute node</h2>
      </div>
      <button class="icon-button" aria-label="Close add node dialog" onclick={onclose}>×</button>
    </header>
    <p>Run this command as an administrator on an Ubuntu or Debian compute server.</p>
    <div class="command-box">
      <code>{command}</code>
      <button onclick={copyCommand}>{copied ? "COPIED" : "COPY"}</button>
    </div>
    <ol>
      <li><span>01</span>Detects amd64 or arm64 automatically</li>
      <li><span>02</span>Installs a persistent systemd agent</li>
      <li><span>03</span>Appears here after its first heartbeat</li>
    </ol>
    <p class="security-note">Use only on a trusted, isolated network. This demo does not provide authentication or TLS.</p>
  </div>
</div>
