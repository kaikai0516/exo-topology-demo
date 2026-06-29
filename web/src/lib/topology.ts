import type { Center, Node, Topology } from "./types";

export type GraphNode =
  | { id: string; kind: "center"; data: Center }
  | { id: string; kind: "compute"; data: Node };

export interface GraphLink {
  source: string;
  target: string;
}

export interface Graph {
  nodes: GraphNode[];
  links: GraphLink[];
}

export interface Summary {
  onlineNodes: number;
  totalNodes: number;
  cpuCores: number;
  memoryBytes: number;
  gpuCount: number;
  gpuMemoryBytes: number;
}

function finite(value: number | undefined): number {
  return Number.isFinite(value) ? (value ?? 0) : 0;
}

export function nodeStateClasses(online: boolean): { node: string; link: string } {
  return online
    ? { node: "is-online", link: "online-link" }
    : { node: "is-offline", link: "offline-link" };
}

export function buildGraph(topology: Topology): Graph {
  const compute = [...topology.nodes].sort((a, b) => a.id.localeCompare(b.id));
  return {
    nodes: [
      { id: topology.center.id, kind: "center", data: topology.center },
      ...compute.map((data): GraphNode => ({ id: data.id, kind: "compute", data }))
    ],
    links: compute.map((node) => ({
      source: topology.center.id,
      target: node.id
    }))
  };
}

export function centerAsNode(center: Center): Node {
  return {
    id: center.id,
    hostname: center.hostname,
    addresses: center.addresses,
    os_name: center.os_name,
    os_version: center.os_version,
    kernel: center.kernel,
    architecture: center.architecture,
    cpu_model: center.cpu_model,
    cpu_cores: center.cpu_cores,
    cpu_usage_percent: center.cpu_usage_percent,
    memory_total_bytes: center.memory_total_bytes,
    memory_used_bytes: center.memory_used_bytes,
    disk_total_bytes: center.disk_total_bytes,
    disk_used_bytes: center.disk_used_bytes,
    gpus: center.gpus,
    agent_version: "center",
    collected_at: center.collected_at,
    last_seen: center.collected_at,
    online: center.online
  };
}

export function summarize(topology: Topology): Summary {
  return topology.nodes.reduce<Summary>(
    (summary, node) => {
      const gpus = node.gpus ?? [];
      summary.onlineNodes += node.online ? 1 : 0;
      summary.totalNodes += 1;
      summary.cpuCores += finite(node.cpu_cores);
      summary.memoryBytes += finite(node.memory_total_bytes);
      summary.gpuCount += gpus.length;
      summary.gpuMemoryBytes += gpus.reduce(
        (total, gpu) => total + finite(gpu.memory_total_bytes),
        0
      );
      return summary;
    },
    {
      onlineNodes: 0,
      totalNodes: 0,
      cpuCores: 0,
      memoryBytes: 0,
      gpuCount: 0,
      gpuMemoryBytes: 0
    }
  );
}
