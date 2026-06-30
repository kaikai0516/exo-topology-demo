<script lang="ts">
  import { onMount } from "svelte";

  import AddNodeModal from "$lib/AddNodeModal.svelte";
  import NodeDrawer from "$lib/NodeDrawer.svelte";
  import PrimaryNav from "$lib/PrimaryNav.svelte";
  import TopologyGraph from "$lib/TopologyGraph.svelte";
  import { connectTopology } from "$lib/api";
  import { centerAsNode, summarize } from "$lib/topology";
  import type { ConnectionState, Node, Topology } from "$lib/types";

  let topology: Topology | undefined = $state();
  let connection: ConnectionState = $state("connecting");
  let selected: Node | undefined = $state();
  let showJoin = $state(false);

  const summary = $derived(
    topology
      ? summarize(topology)
      : {
          onlineNodes: 0,
          totalNodes: 0,
          cpuCores: 0,
          memoryBytes: 0,
          gpuCount: 0,
          gpuMemoryBytes: 0
        }
  );
  const centerNode = $derived(topology ? centerAsNode(topology.center) : undefined);

  const formatBytes = (value: number) => {
    if (value === 0) return "0 GB";
    const gib = value / 1024 ** 3;
    return `${gib >= 10 ? gib.toFixed(0) : gib.toFixed(1)} GB`;
  };

  onMount(() =>
    connectTopology(
      (snapshot) => {
        topology = snapshot;
        if (selected) {
          selected =
            selected.id === snapshot.center.id
              ? centerAsNode(snapshot.center)
              : snapshot.nodes.find((node) => node.id === selected?.id);
        }
      },
      (state) => (connection = state)
    )
  );
</script>

<div class="app-shell">
  <header class="app-header">
    <a class="brand" href="/" aria-label="exo topology home">
      <span class="brand-glyph">✣</span>
      <span><strong>exo</strong><small>TOPOLOGY</small></span>
    </a>

    <PrimaryNav />

    <div class="header-actions">
      <span class={`connection ${connection}`}>
        <i></i>{connection === "live" ? "LIVE" : connection === "error" ? "RECONNECTING" : "CONNECTING"}
      </span>
      <span class="header-count"><strong>{summary.onlineNodes}</strong> / {summary.totalNodes} ONLINE</span>
      <button class="add-node" onclick={() => (showJoin = true)}><span>＋</span> ADD NODE</button>
    </div>
  </header>

  <main class="dashboard">
    <aside class="summary-rail" aria-label="Cluster summary">
      <div class="rail-title"><span>CLUSTER</span><small>LIVE INVENTORY</small></div>
      {#if centerNode}
        <button class="center-card" onclick={() => (selected = centerNode)} aria-label="Open center server details">
          <span class="center-card-label">CENTER SERVER</span>
          <strong>{centerNode.hostname}</strong>
          <small>{topology?.center.address}</small>
          <div class="center-card-grid">
            <span>{centerNode.os_name || centerNode.architecture || "N/A"}</span>
            <span>{centerNode.cpu_cores ?? 0} CORES</span>
            <span>{formatBytes(centerNode.memory_total_bytes ?? 0)} RAM</span>
            <span>{centerNode.gpus?.length ?? 0} GPU</span>
          </div>
        </button>
      {/if}
      <div class="metric primary">
        <span>ONLINE NODES</span>
        <strong>{summary.onlineNodes}<small>/{summary.totalNodes}</small></strong>
      </div>
      <div class="metric"><span>CPU CORES</span><strong>{summary.cpuCores}</strong></div>
      <div class="metric"><span>TOTAL RAM</span><strong>{formatBytes(summary.memoryBytes)}</strong></div>
      <div class="metric"><span>ACCELERATORS</span><strong>{summary.gpuCount}</strong></div>
      <div class="metric"><span>GPU MEMORY</span><strong>{formatBytes(summary.gpuMemoryBytes)}</strong></div>
      <footer><i></i> Snapshot stream<br />auto-refresh enabled</footer>
    </aside>

    <section class="topology-panel">
      <div class="panel-heading">
        <div><span>NETWORK MAP</span><small>LIVE / RADIAL</small></div>
        <div class="legend"><span class="online-key">ONLINE</span><span class="offline-key">OFFLINE</span></div>
      </div>

      {#if topology}
        <TopologyGraph
          center={topology.center}
          centerNode={centerNode}
          nodes={topology.nodes}
          onselect={(node) => (selected = node)}
        />
      {:else}
        <div class="loading-state"><i></i><span>Acquiring topology snapshot…</span></div>
      {/if}

      <div class="canvas-corners" aria-hidden="true"><i></i><i></i><i></i><i></i></div>
    </section>
  </main>
</div>

{#if selected}
  <NodeDrawer node={selected} onclose={() => (selected = undefined)} />
{/if}

{#if showJoin}
  <AddNodeModal onclose={() => (showJoin = false)} />
{/if}
