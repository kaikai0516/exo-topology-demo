import { describe, expect, it } from "vitest";

import {
  canStartDeployment,
  createDeploymentTask,
  resolveDeploymentNodeNames
} from "./deploy";
import type { Node } from "./types";

const onlineNodes: Node[] = [
  { id: "node-1", hostname: "alpha", online: true },
  { id: "node-2", hostname: "beta", online: true }
];

describe("resolveDeploymentNodeNames", () => {
  it("returns every online node for auto deployments", () => {
    expect(resolveDeploymentNodeNames(onlineNodes, "auto", [])).toEqual(["alpha", "beta"]);
  });

  it("returns only selected nodes for manual deployments", () => {
    expect(resolveDeploymentNodeNames(onlineNodes, "manual", ["node-2"])).toEqual(["beta"]);
  });
});

describe("canStartDeployment", () => {
  it("requires at least one manual node selection", () => {
    expect(
      canStartDeployment({
        loading: false,
        loadError: "",
        nodes: onlineNodes,
        strategy: "manual",
        selectedNodeIds: []
      })
    ).toBe(false);
  });
});

describe("createDeploymentTask", () => {
  it("creates a simulated deploying task with the chosen node targets", () => {
    expect(
      createDeploymentTask({
        id: 3,
        model: "Qwen 2.5 32B",
        quantization: "4-bit",
        context: "8K",
        strategy: "manual",
        nodes: onlineNodes,
        selectedNodeIds: ["node-2"]
      })
    ).toEqual({
      id: 3,
      model: "Qwen 2.5 32B",
      quantization: "4-bit",
      context: "8K",
      strategy: "manual",
      nodes: ["beta"],
      status: "DEPLOYING"
    });
  });
});
