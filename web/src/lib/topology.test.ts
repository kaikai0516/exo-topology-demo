import { describe, expect, it } from "vitest";

import type { Topology } from "./types";
import * as topology from "./topology";

const snapshot = {
  center: {
    id: "center",
    hostname: "exo-center",
    address: "10.0.0.8:43127",
    online: true,
    addresses: ["10.0.0.8"],
    os_name: "Ubuntu",
    os_version: "24.04",
    kernel: "6.8.0",
    architecture: "amd64",
    cpu_model: "EPYC",
    cpu_cores: 24,
    memory_total_bytes: 48_000,
    memory_used_bytes: 16_000,
    disk_total_bytes: 900_000,
    disk_used_bytes: 250_000,
    gpus: [{ vendor: "AMD", model: "W7900", memory_total_bytes: 48_000 }],
    collected_at: "2026-06-29T03:30:00Z"
  },
  nodes: [
    {
      id: "node-1",
      hostname: "gpu-a",
      addresses: ["10.0.0.20"],
      online: true,
      cpu_model: "EPYC",
      cpu_cores: 32,
      cpu_usage_percent: 24,
      memory_total_bytes: 64_000,
      memory_used_bytes: 32_000,
      disk_total_bytes: 1_000_000,
      disk_used_bytes: 300_000,
      gpus: [
        { vendor: "NVIDIA", model: "RTX", memory_total_bytes: 24_000 },
        { vendor: "AMD", model: "Radeon", memory_total_bytes: 16_000 }
      ],
      last_seen: "2026-06-29T04:00:00Z"
    },
    {
      id: "node-2",
      hostname: "cpu-b",
      addresses: [],
      online: false,
      cpu_model: "Xeon",
      cpu_cores: 16,
      memory_total_bytes: 32_000,
      memory_used_bytes: 8_000,
      disk_total_bytes: 500_000,
      disk_used_bytes: 100_000,
      gpus: [{ vendor: "AMD", model: "Unknown metrics" }],
      last_seen: "2026-06-29T03:00:00Z"
    }
  ]
} as unknown as Topology;

describe("buildGraph", () => {
  it("places the center first and connects every compute node to it", () => {
    const graph = topology.buildGraph(snapshot);

    expect(graph.nodes.map((node) => node.id)).toEqual([
      "center",
      "node-1",
      "node-2"
    ]);
    expect(graph.links).toEqual([
      { source: "center", target: "node-1" },
      { source: "center", target: "node-2" }
    ]);
  });
});

describe("summarize", () => {
  it("counts online nodes while totaling hardware across all nodes", () => {
    expect(topology.summarize(snapshot)).toEqual({
      onlineNodes: 1,
      totalNodes: 2,
      cpuCores: 48,
      memoryBytes: 96_000,
      gpuCount: 3,
      gpuMemoryBytes: 40_000
    });
  });

  it("treats missing GPU metrics as zero instead of producing NaN", () => {
    const summary = topology.summarize({
      ...snapshot,
      nodes: [snapshot.nodes[1]]
    });

    expect(summary.gpuMemoryBytes).toBe(0);
    expect(Number.isNaN(summary.gpuMemoryBytes)).toBe(false);
  });
});

describe("nodeStateClasses", () => {
  it("maps online and offline nodes to distinct node and link classes", () => {
    expect(topology.nodeStateClasses(true)).toEqual({
      node: "is-online",
      link: "online-link"
    });
    expect(topology.nodeStateClasses(false)).toEqual({
      node: "is-offline",
      link: "offline-link"
    });
  });
});

describe("centerAsNode", () => {
  it("converts center inventory into drawer-friendly node details", () => {
    expect((topology as any).centerAsNode(snapshot.center)).toMatchObject({
      id: "center",
      hostname: "exo-center",
      addresses: ["10.0.0.8"],
      os_name: "Ubuntu",
      cpu_model: "EPYC",
      cpu_cores: 24,
      online: true
    });
  });
});
