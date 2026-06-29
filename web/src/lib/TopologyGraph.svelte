<script lang="ts">
  import { scaleLinear } from "d3";
  import { onMount } from "svelte";

  import { nodeStateClasses } from "./topology";
  import type { Center, Node } from "./types";

  let {
    center,
    centerNode,
    nodes,
    onselect
  }: {
    center: Center;
    centerNode?: Node;
    nodes: Node[];
    onselect: (node: Node) => void;
  } = $props();

  let host: HTMLDivElement;
  let width = $state(900);
  let height = $state(620);

  const ordered = $derived([...nodes].sort((a, b) => a.id.localeCompare(b.id)));
  const radius = $derived(Math.max(120, Math.min(width, height) * 0.34));
  const angle = $derived(
    scaleLinear()
      .domain([0, Math.max(ordered.length, 1)])
      .range([-Math.PI / 2, Math.PI * 1.5])
  );
  const positions = $derived(
    ordered.map((node, index) => ({
      node,
      x: width / 2 + Math.cos(angle(index)) * radius,
      y: height / 2 + Math.sin(angle(index)) * radius
    }))
  );

  onMount(() => {
    const resize = () => {
      const rect = host.getBoundingClientRect();
      width = Math.max(320, rect.width);
      height = Math.max(420, rect.height);
    };
    const observer = new ResizeObserver(resize);
    observer.observe(host);
    resize();
    return () => observer.disconnect();
  });
</script>

<div class="topology-host" bind:this={host}>
  <svg
    class="topology-svg"
    viewBox={`0 0 ${width} ${height}`}
    role="img"
    aria-label={`Topology with ${nodes.length} compute nodes`}
  >
    <defs>
      <filter id="node-glow" x="-100%" y="-100%" width="300%" height="300%">
        <feGaussianBlur stdDeviation="6" result="blur" />
        <feMerge>
          <feMergeNode in="blur" />
          <feMergeNode in="SourceGraphic" />
        </feMerge>
      </filter>
      <radialGradient id="center-fill">
        <stop offset="0%" stop-color="#fff8a3" />
        <stop offset="100%" stop-color="#e8ce37" />
      </radialGradient>
    </defs>

    <g class="links">
      {#each positions as position (position.node.id)}
        <line
          class={nodeStateClasses(position.node.online).link}
          x1={width / 2}
          y1={height / 2}
          x2={position.x}
          y2={position.y}
        />
      {/each}
    </g>

    <g
      class="center-node is-clickable"
      transform={`translate(${width / 2} ${height / 2})`}
      role="button"
      tabindex="0"
      aria-label={`Open details for ${center.hostname}`}
      onclick={() => centerNode && onselect(centerNode)}
      onkeydown={(event) => {
        if ((event.key === "Enter" || event.key === " ") && centerNode) onselect(centerNode);
      }}
    >
      <circle class="center-orbit" r="59" />
      <circle class="center-core" r="38" filter="url(#node-glow)" />
      <path d="M-12 -9H12V9H-12ZM-7 -4V4M0 -4V4M7 -4V4" />
      <text class="node-name" y="72">{center.hostname}</text>
      <text class="node-meta" y="90">{center.cpu_cores ?? 0}C · {center.gpus?.length ?? 0} GPU</text>
      <text class="node-meta" y="106">{center.address}</text>
    </g>

    {#each positions as position (position.node.id)}
      <g
        class={`compute-node ${nodeStateClasses(position.node.online).node}`}
        transform={`translate(${position.x} ${position.y})`}
        role="button"
        tabindex="0"
        aria-label={`Open details for ${position.node.hostname}`}
        onclick={() => onselect(position.node)}
        onkeydown={(event) => {
          if (event.key === "Enter" || event.key === " ") onselect(position.node);
        }}
      >
        <circle class="node-pulse" r="31" />
        <circle class="node-disc" r="23" filter={position.node.online ? "url(#node-glow)" : undefined} />
        <path d="M-9 -7H9V7H-9ZM-5 -2H5M-5 2H2" />
        <circle class="status-dot" cx="18" cy="-18" r="5" />
        <text class="node-name" y="45">{position.node.hostname}</text>
        <text class="node-meta" y="62">
          {position.node.cpu_cores ?? 0}C · {position.node.gpus?.length ?? 0} GPU
        </text>
      </g>
    {/each}
  </svg>

  {#if nodes.length === 0}
    <div class="empty-state">
      <span class="empty-mark">＋</span>
      <p>No compute nodes discovered</p>
      <small>Run the join command on a Linux server to build this topology.</small>
    </div>
  {/if}
</div>
