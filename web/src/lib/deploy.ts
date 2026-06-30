import type { Node } from "./types";

export type DeploymentStrategy = "auto" | "manual";
export type DeploymentTaskStatus = "DEPLOYING" | "RUNNING" | "STOPPED";

export type DeploymentTask = {
  id: number;
  model: string;
  quantization: string;
  context: string;
  strategy: DeploymentStrategy;
  nodes: string[];
  status: DeploymentTaskStatus;
};

type DeploymentState = {
  loading: boolean;
  loadError: string;
  nodes: Node[];
  strategy: DeploymentStrategy;
  selectedNodeIds: string[];
};

type CreateDeploymentTaskArgs = {
  id: number;
  model: string;
  quantization: string;
  context: string;
  strategy: DeploymentStrategy;
  nodes: Node[];
  selectedNodeIds: string[];
};

export function resolveDeploymentNodeNames(
  nodes: Node[],
  strategy: DeploymentStrategy,
  selectedNodeIds: string[]
) {
  if (strategy === "auto") {
    return nodes.map((node) => node.hostname);
  }

  return nodes
    .filter((node) => selectedNodeIds.includes(node.id))
    .map((node) => node.hostname);
}

export function canStartDeployment(state: DeploymentState) {
  return (
    !state.loading &&
    !state.loadError &&
    state.nodes.length > 0 &&
    (state.strategy === "auto" || state.selectedNodeIds.length > 0)
  );
}

export function createDeploymentTask(args: CreateDeploymentTaskArgs): DeploymentTask {
  return {
    id: args.id,
    model: args.model,
    quantization: args.quantization,
    context: args.context,
    strategy: args.strategy,
    nodes: resolveDeploymentNodeNames(args.nodes, args.strategy, args.selectedNodeIds),
    status: "DEPLOYING"
  };
}
