<script lang="ts">
  import type { Node } from "./types";

  let { node, onclose }: { node: Node; onclose: () => void } = $props();

  const bytes = (value?: number) => {
    if (value === undefined || !Number.isFinite(value)) return "N/A";
    const units = ["B", "KB", "MB", "GB", "TB"];
    let amount = value;
    let unit = 0;
    while (amount >= 1024 && unit < units.length - 1) {
      amount /= 1024;
      unit += 1;
    }
    return `${amount.toFixed(amount >= 10 || unit === 0 ? 0 : 1)} ${units[unit]}`;
  };

  const metric = (value?: number, suffix = "") =>
    value === undefined || !Number.isFinite(value) ? "N/A" : `${value}${suffix}`;
</script>

<svelte:window
  onkeydown={(event) => {
    if (event.key === "Escape") onclose();
  }}
/>

<button class="drawer-scrim" aria-label="Close node details" onclick={onclose}></button>
<aside class="node-drawer" aria-label={`${node.hostname} details`}>
  <header class="drawer-header">
    <div>
      <span class:online={node.online} class="status-label">
        {node.online ? "ONLINE" : "OFFLINE"}
      </span>
      <h2>{node.hostname}</h2>
      <code>{node.id}</code>
    </div>
    <button class="icon-button" aria-label="Close node details" onclick={onclose}>×</button>
  </header>

  <div class="drawer-scroll">
    <section>
      <h3>Network & system</h3>
      <dl class="detail-grid">
        <div><dt>IP</dt><dd>{node.addresses?.join(", ") || "N/A"}</dd></div>
        <div><dt>OS</dt><dd>{[node.os_name, node.os_version].filter(Boolean).join(" ") || "N/A"}</dd></div>
        <div><dt>Kernel</dt><dd>{node.kernel || "N/A"}</dd></div>
        <div><dt>Architecture</dt><dd>{node.architecture || "N/A"}</dd></div>
      </dl>
    </section>

    <section>
      <h3>Compute</h3>
      <dl class="detail-grid">
        <div class="wide"><dt>Processor</dt><dd>{node.cpu_model || "N/A"}</dd></div>
        <div><dt>Logical cores</dt><dd>{metric(node.cpu_cores)}</dd></div>
        <div><dt>CPU load</dt><dd>{metric(node.cpu_usage_percent, "%")}</dd></div>
        <div><dt>Memory</dt><dd>{bytes(node.memory_used_bytes)} / {bytes(node.memory_total_bytes)}</dd></div>
        <div><dt>Root disk</dt><dd>{bytes(node.disk_used_bytes)} / {bytes(node.disk_total_bytes)}</dd></div>
      </dl>
    </section>

    <section>
      <h3>Accelerators <span>{node.gpus?.length ?? 0}</span></h3>
      {#if node.gpus?.length}
        <div class="gpu-list">
          {#each node.gpus as gpu}
            <article class="gpu-card">
              <div><span>{gpu.vendor}</span><strong>{gpu.model}</strong></div>
              <dl>
                <div><dt>VRAM</dt><dd>{bytes(gpu.memory_used_bytes)} / {bytes(gpu.memory_total_bytes)}</dd></div>
                <div><dt>Load</dt><dd>{metric(gpu.utilization_percent, "%")}</dd></div>
                <div><dt>Temp</dt><dd>{metric(gpu.temperature_celsius, "°C")}</dd></div>
              </dl>
            </article>
          {/each}
        </div>
      {:else}
        <p class="muted">No GPU reported.</p>
      {/if}
    </section>

    <footer class="node-timestamps">
      <span>Last heartbeat</span>
      <time datetime={node.last_seen}>{node.last_seen ? new Date(node.last_seen).toLocaleString() : "N/A"}</time>
      <span>Agent</span><strong>{node.agent_version || "N/A"}</strong>
    </footer>
  </div>
</aside>
