# Model Deployment Console Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a responsive, frontend-only `/deploy` console that reads online topology nodes and simulates model deployment tasks without adding backend behavior.

**Architecture:** Keep deployment domain types, fixtures, estimates, and state transitions in a pure TypeScript module. Build focused Svelte components for primary navigation, deployment configuration, and task rendering; let the route own topology loading and timer lifecycle. Use Testing Library for component behavior and fake timers for deterministic task progress.

**Tech Stack:** Svelte 5, SvelteKit static adapter, TypeScript, Vitest, Testing Library, jsdom, existing `/api/topology` API.

---

## File Map

- Create `web/src/lib/deployment.ts`: deployment types, static model catalog, fixtures, estimates, task creation, and pure state transitions.
- Create `web/src/lib/deployment.test.ts`: pure domain tests.
- Create `web/src/lib/PrimaryNav.svelte`: shared topology/deploy navigation.
- Create `web/src/lib/PrimaryNav.test.ts`: navigation and active-state tests.
- Create `web/src/lib/DeploymentForm.svelte`: deployment controls, validation, and draft event.
- Create `web/src/lib/DeploymentForm.test.ts`: form interaction tests.
- Create `web/src/lib/DeploymentList.svelte`: summaries, task cards, and action events.
- Create `web/src/lib/DeploymentList.test.ts`: task rendering and actions.
- Create `web/src/routes/deploy/+page.svelte`: topology loading, task ownership, timers, and page composition.
- Create `web/src/routes/deploy/page.test.ts`: route integration and timer cleanup tests.
- Create `web/src/test-setup.ts`: Testing Library cleanup and DOM matchers.
- Modify `web/vite.config.ts`: enable jsdom and the setup file for tests.
- Modify `web/package.json` and `web/pnpm-lock.yaml`: add component-test dependencies.
- Modify `web/src/routes/+page.svelte`: render shared primary navigation.
- Modify `web/src/app.css`: navigation, deployment console, responsive, focus, and reduced-motion styles.

### Task 1: Install and Configure Svelte Component Testing

**Files:**
- Modify: `web/package.json`
- Modify: `web/pnpm-lock.yaml`
- Modify: `web/vite.config.ts`
- Create: `web/src/test-setup.ts`

- [ ] **Step 1: Add the test dependencies**

Run:

```powershell
pnpm --dir web add -D @testing-library/svelte @testing-library/jest-dom jsdom
```

Expected: `package.json` and `pnpm-lock.yaml` add the three dev dependencies without changing application dependencies.

- [ ] **Step 2: Configure the DOM test environment**

Create `web/src/test-setup.ts`:

```ts
import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/svelte";
import { afterEach } from "vitest";

afterEach(() => cleanup());
```

Change the `test` block in `web/vite.config.ts` to:

```ts
test: {
  environment: "jsdom",
  include: ["src/**/*.test.ts"],
  setupFiles: ["./src/test-setup.ts"]
}
```

- [ ] **Step 3: Verify existing tests still pass**

Run:

```powershell
pnpm --dir web test
```

Expected: existing `api.test.ts` and `topology.test.ts` pass in jsdom.

- [ ] **Step 4: Commit the test harness**

```powershell
git add web/package.json web/pnpm-lock.yaml web/vite.config.ts web/src/test-setup.ts
git commit -m "test: configure svelte component testing"
```

### Task 2: Build the Deployment Domain Model

**Files:**
- Create: `web/src/lib/deployment.ts`
- Create: `web/src/lib/deployment.test.ts`

- [ ] **Step 1: Write failing domain tests**

Create `web/src/lib/deployment.test.ts`:

```ts
import { describe, expect, it } from "vitest";

import {
  advanceTask,
  createDeploymentTask,
  estimateMemory,
  onlineNodes
} from "./deployment";
import type { Node } from "./types";

const nodes = [
  { id: "online", hostname: "gpu-a", online: true },
  { id: "offline", hostname: "gpu-b", online: false }
] as Node[];

describe("deployment domain", () => {
  it("filters deployment targets to online compute nodes", () => {
    expect(onlineNodes(nodes).map((node) => node.id)).toEqual(["online"]);
  });

  it("looks up a stable display-only memory estimate", () => {
    expect(estimateMemory("qwen-2.5-32b", "4-bit")).toBe("20 GB");
    expect(estimateMemory("llama-3.1-8b", "FP16")).toBe("18 GB");
  });

  it("creates a queued simulated task from a draft", () => {
    expect(
      createDeploymentTask(
        {
          modelId: "llama-3.1-8b",
          quantization: "8-bit",
          contextLength: "8K",
          placement: "manual",
          targets: ["gpu-a"]
        },
        "task-4",
        "2026-06-30T08:00:00.000Z"
      )
    ).toMatchObject({
      id: "task-4",
      modelName: "Llama 3.1 8B",
      status: "QUEUED",
      progress: 0,
      simulated: true
    });
  });

  it("advances queued and deploying tasks without changing stopped tasks", () => {
    const queued = createDeploymentTask(
      {
        modelId: "llama-3.1-8b",
        quantization: "4-bit",
        contextLength: "4K",
        placement: "automatic",
        targets: ["gpu-a"]
      },
      "task-5",
      "2026-06-30T08:00:00.000Z"
    );
    expect(advanceTask(queued)).toMatchObject({ status: "DEPLOYING", progress: 8 });
    expect(advanceTask({ ...queued, status: "DEPLOYING", progress: 96 })).toMatchObject({
      status: "RUNNING",
      progress: 100
    });
    expect(advanceTask({ ...queued, status: "STOPPED" })).toMatchObject({
      status: "STOPPED",
      progress: 0
    });
  });
});
```

- [ ] **Step 2: Run the test and verify the red state**

Run:

```powershell
pnpm --dir web test -- src/lib/deployment.test.ts
```

Expected: FAIL because `./deployment` does not exist.

- [ ] **Step 3: Implement the pure deployment module**

Create `web/src/lib/deployment.ts` with these public contracts and behavior:

```ts
import type { Node } from "./types";

export type Quantization = "4-bit" | "8-bit" | "FP16";
export type ContextLength = "4K" | "8K" | "16K" | "32K";
export type PlacementMode = "automatic" | "manual";
export type DeploymentStatus = "QUEUED" | "DEPLOYING" | "RUNNING" | "STOPPED";

export interface ModelOption {
  id: string;
  name: string;
  family: string;
  memory: Record<Quantization, string>;
}

export interface DeploymentDraft {
  modelId: string;
  quantization: Quantization;
  contextLength: ContextLength;
  placement: PlacementMode;
  targets: string[];
}

export interface DeploymentTask {
  id: string;
  modelId: string;
  modelName: string;
  quantization: Quantization;
  contextLength: ContextLength;
  placement: PlacementMode;
  targets: string[];
  progress: number;
  status: DeploymentStatus;
  createdAt: string;
  simulated: true;
}

export const MODEL_OPTIONS: ModelOption[] = [
  {
    id: "qwen-2.5-32b",
    name: "Qwen 2.5 32B",
    family: "Qwen",
    memory: { "4-bit": "20 GB", "8-bit": "36 GB", FP16: "68 GB" }
  },
  {
    id: "llama-3.1-8b",
    name: "Llama 3.1 8B",
    family: "Llama",
    memory: { "4-bit": "6 GB", "8-bit": "10 GB", FP16: "18 GB" }
  },
  {
    id: "deepseek-r1-14b",
    name: "DeepSeek-R1 Distill Qwen 14B",
    family: "DeepSeek",
    memory: { "4-bit": "10 GB", "8-bit": "18 GB", FP16: "32 GB" }
  }
];

export const INITIAL_TASKS: DeploymentTask[] = [
  {
    id: "fixture-running",
    modelId: "llama-3.1-8b",
    modelName: "Llama 3.1 8B",
    quantization: "4-bit",
    contextLength: "8K",
    placement: "automatic",
    targets: ["compute-01", "compute-02"],
    progress: 100,
    status: "RUNNING",
    createdAt: "2026-06-30T07:40:00.000Z",
    simulated: true
  },
  {
    id: "fixture-deploying",
    modelId: "deepseek-r1-14b",
    modelName: "DeepSeek-R1 Distill Qwen 14B",
    quantization: "8-bit",
    contextLength: "16K",
    placement: "manual",
    targets: ["compute-03"],
    progress: 64,
    status: "DEPLOYING",
    createdAt: "2026-06-30T07:50:00.000Z",
    simulated: true
  },
  {
    id: "fixture-stopped",
    modelId: "qwen-2.5-32b",
    modelName: "Qwen 2.5 32B",
    quantization: "4-bit",
    contextLength: "32K",
    placement: "manual",
    targets: ["compute-04"],
    progress: 27,
    status: "STOPPED",
    createdAt: "2026-06-30T07:20:00.000Z",
    simulated: true
  }
];

export const onlineNodes = (nodes: Node[]) => nodes.filter((node) => node.online);

export function estimateMemory(modelId: string, quantization: Quantization): string {
  return MODEL_OPTIONS.find((model) => model.id === modelId)?.memory[quantization] ?? "N/A";
}

export function createDeploymentTask(
  draft: DeploymentDraft,
  id: string,
  createdAt: string
): DeploymentTask {
  const model = MODEL_OPTIONS.find((option) => option.id === draft.modelId);
  if (!model) throw new Error(`Unknown model: ${draft.modelId}`);
  return {
    ...draft,
    id,
    modelName: model.name,
    progress: 0,
    status: "QUEUED",
    createdAt,
    simulated: true
  };
}

export function advanceTask(task: DeploymentTask): DeploymentTask {
  if (task.status === "QUEUED") return { ...task, status: "DEPLOYING", progress: 8 };
  if (task.status !== "DEPLOYING") return task;
  const progress = Math.min(100, task.progress + 8);
  return { ...task, progress, status: progress === 100 ? "RUNNING" : "DEPLOYING" };
}
```

- [ ] **Step 4: Run the domain tests**

Run:

```powershell
pnpm --dir web test -- src/lib/deployment.test.ts
```

Expected: 4 tests PASS.

- [ ] **Step 5: Commit the domain model**

```powershell
git add web/src/lib/deployment.ts web/src/lib/deployment.test.ts
git commit -m "feat: add simulated deployment domain"
```

### Task 3: Add Shared Primary Navigation

**Files:**
- Create: `web/src/lib/PrimaryNav.svelte`
- Create: `web/src/lib/PrimaryNav.test.ts`
- Modify: `web/src/routes/+page.svelte`

- [ ] **Step 1: Write the failing navigation test**

Create `web/src/lib/PrimaryNav.test.ts`:

```ts
import { render, screen } from "@testing-library/svelte";
import { describe, expect, it } from "vitest";

import PrimaryNav from "./PrimaryNav.svelte";

describe("PrimaryNav", () => {
  it("links both pages and marks the active destination", () => {
    render(PrimaryNav, { active: "deploy" });
    expect(screen.getByRole("link", { name: "Topology" })).toHaveAttribute("href", "/");
    expect(screen.getByRole("link", { name: "Model deploy" })).toHaveAttribute(
      "aria-current",
      "page"
    );
  });
});
```

- [ ] **Step 2: Run the test and verify it fails**

Run:

```powershell
pnpm --dir web test -- src/lib/PrimaryNav.test.ts
```

Expected: FAIL because `PrimaryNav.svelte` does not exist.

- [ ] **Step 3: Implement navigation and use it on the topology page**

Create `web/src/lib/PrimaryNav.svelte`:

```svelte
<script lang="ts">
  let { active }: { active: "topology" | "deploy" } = $props();
</script>

<nav class="primary-nav" aria-label="Primary">
  <a href="/" aria-current={active === "topology" ? "page" : undefined}>Topology</a>
  <a href="/deploy" aria-current={active === "deploy" ? "page" : undefined}>Model deploy</a>
</nav>
```

Import `PrimaryNav` in `web/src/routes/+page.svelte` and render this immediately after the brand link:

```svelte
<PrimaryNav active="topology" />
```

- [ ] **Step 4: Run the navigation test**

Run:

```powershell
pnpm --dir web test -- src/lib/PrimaryNav.test.ts
```

Expected: PASS.

- [ ] **Step 5: Commit navigation**

```powershell
git add web/src/lib/PrimaryNav.svelte web/src/lib/PrimaryNav.test.ts web/src/routes/+page.svelte
git commit -m "feat: add primary application navigation"
```

### Task 4: Build the Deployment Form

**Files:**
- Create: `web/src/lib/DeploymentForm.svelte`
- Create: `web/src/lib/DeploymentForm.test.ts`

- [ ] **Step 1: Write failing form interaction tests**

Create `web/src/lib/DeploymentForm.test.ts`:

```ts
import { fireEvent, render, screen } from "@testing-library/svelte";
import { describe, expect, it, vi } from "vitest";

import DeploymentForm from "./DeploymentForm.svelte";
import type { Node } from "./types";

const nodes = [
  { id: "node-1", hostname: "compute-01", online: true },
  { id: "node-2", hostname: "compute-02", online: true }
] as Node[];

describe("DeploymentForm", () => {
  it("shows estimates and submits every online node in automatic mode", async () => {
    const onsubmit = vi.fn();
    render(DeploymentForm, { nodes, topologyState: "ready", onsubmit });
    expect(screen.getByText("20 GB")).toBeInTheDocument();
    await fireEvent.click(screen.getByRole("button", { name: "Deploy model" }));
    expect(onsubmit).toHaveBeenCalledWith(
      expect.objectContaining({ placement: "automatic", targets: ["compute-01", "compute-02"] })
    );
  });

  it("requires a checked node in manual mode", async () => {
    const onsubmit = vi.fn();
    render(DeploymentForm, { nodes, topologyState: "ready", onsubmit });
    await fireEvent.click(screen.getByLabelText("Manual"));
    expect(screen.getByRole("button", { name: "Deploy model" })).toBeDisabled();
    await fireEvent.click(screen.getByLabelText("compute-01"));
    expect(screen.getByRole("button", { name: "Deploy model" })).toBeEnabled();
  });

  it("disables deployment when topology is unavailable", () => {
    render(DeploymentForm, { nodes: [], topologyState: "error", onsubmit: vi.fn() });
    expect(screen.getByText("Node discovery unavailable")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Deploy model" })).toBeDisabled();
  });
});
```

- [ ] **Step 2: Run the test and verify it fails**

Run:

```powershell
pnpm --dir web test -- src/lib/DeploymentForm.test.ts
```

Expected: FAIL because `DeploymentForm.svelte` does not exist.

- [ ] **Step 3: Implement the form**

Create `web/src/lib/DeploymentForm.svelte`:

```svelte
<script lang="ts">
  import {
    MODEL_OPTIONS,
    estimateMemory,
    type ContextLength,
    type DeploymentDraft,
    type PlacementMode,
    type Quantization
  } from "./deployment";
  import type { Node } from "./types";

  type TopologyState = "loading" | "ready" | "empty" | "error";

  let {
    nodes,
    topologyState,
    onsubmit
  }: {
    nodes: Node[];
    topologyState: TopologyState;
    onsubmit: (draft: DeploymentDraft) => void;
  } = $props();

  let modelId = $state("qwen-2.5-32b");
  let quantization: Quantization = $state("4-bit");
  let contextLength: ContextLength = $state("16K");
  let placement: PlacementMode = $state("automatic");
  let selectedIds: string[] = $state([]);

  const estimate = $derived(estimateMemory(modelId, quantization));
  const canSubmit = $derived(
    topologyState === "ready" &&
      nodes.length > 0 &&
      (placement === "automatic" || selectedIds.length > 0)
  );

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (!canSubmit) return;
    const selected =
      placement === "automatic"
        ? nodes
        : nodes.filter((node) => selectedIds.includes(node.id));
    onsubmit({
      modelId,
      quantization,
      contextLength,
      placement,
      targets: selected.map((node) => node.hostname)
    });
  }
</script>

<form class="deploy-form" onsubmit={submit}>
  <div class="deploy-kicker"><span>NEW DEPLOYMENT</span><b>SIMULATION ONLY</b></div>

  <label>
    <span>Model</span>
    <select bind:value={modelId}>
      {#each MODEL_OPTIONS as model}
        <option value={model.id}>{model.name}</option>
      {/each}
    </select>
  </label>

  <div class="deploy-form-grid">
    <label>
      <span>Quantization</span>
      <select bind:value={quantization}>
        <option value="4-bit">4-bit</option>
        <option value="8-bit">8-bit</option>
        <option value="FP16">FP16</option>
      </select>
    </label>
    <label>
      <span>Context</span>
      <select bind:value={contextLength}>
        <option value="4K">4K</option>
        <option value="8K">8K</option>
        <option value="16K">16K</option>
        <option value="32K">32K</option>
      </select>
    </label>
  </div>

  <fieldset>
    <legend>Placement</legend>
    <label><input type="radio" bind:group={placement} value="automatic" /> Automatic</label>
    <label><input type="radio" bind:group={placement} value="manual" /> Manual</label>
  </fieldset>

  <section class="deploy-targets" aria-live="polite">
    {#if topologyState === "loading"}
      <p>Scanning topology…</p>
    {:else if topologyState === "error"}
      <p class="deploy-error">Node discovery unavailable</p>
    {:else if topologyState === "empty"}
      <p class="deploy-error">No online compute nodes</p>
    {:else if placement === "manual"}
      {#each nodes as node (node.id)}
        <label>
          <input type="checkbox" bind:group={selectedIds} value={node.id} />
          {node.hostname}
        </label>
      {/each}
      {#if selectedIds.length === 0}
        <p class="deploy-hint">Select at least one online node.</p>
      {/if}
    {:else}
      <p>{nodes.length} online nodes will be selected automatically.</p>
    {/if}
  </section>

  <div class="deploy-estimate">
    <span>Estimated model memory</span>
    <strong>{estimate}</strong>
  </div>
  <button class="deploy-submit" type="submit" disabled={!canSubmit}>Deploy model</button>
</form>
```

- [ ] **Step 4: Run the form tests and type checker**

Run:

```powershell
pnpm --dir web test -- src/lib/DeploymentForm.test.ts
pnpm --dir web check
```

Expected: 3 tests PASS and `svelte-check` reports 0 errors.

- [ ] **Step 5: Commit the form**

```powershell
git add web/src/lib/DeploymentForm.svelte web/src/lib/DeploymentForm.test.ts
git commit -m "feat: add model deployment form"
```

### Task 5: Build the Deployment Task List

**Files:**
- Create: `web/src/lib/DeploymentList.svelte`
- Create: `web/src/lib/DeploymentList.test.ts`

- [ ] **Step 1: Write failing task-list tests**

Create `web/src/lib/DeploymentList.test.ts`:

```ts
import { fireEvent, render, screen } from "@testing-library/svelte";
import { describe, expect, it, vi } from "vitest";

import { INITIAL_TASKS } from "./deployment";
import DeploymentList from "./DeploymentList.svelte";

describe("DeploymentList", () => {
  it("renders summaries and simulation labels", () => {
    render(DeploymentList, { tasks: INITIAL_TASKS, onstop: vi.fn(), onremove: vi.fn() });
    expect(screen.getByText("3 total")).toBeInTheDocument();
    expect(screen.getByText("1 running")).toBeInTheDocument();
    expect(screen.getAllByText("SIMULATION")).toHaveLength(3);
  });

  it("emits status-specific task actions", async () => {
    const onstop = vi.fn();
    const onremove = vi.fn();
    render(DeploymentList, { tasks: INITIAL_TASKS, onstop, onremove });
    await fireEvent.click(screen.getByRole("button", { name: "Stop Llama 3.1 8B" }));
    await fireEvent.click(screen.getByRole("button", { name: "Remove Qwen 2.5 32B" }));
    expect(onstop).toHaveBeenCalledWith("fixture-running");
    expect(onremove).toHaveBeenCalledWith("fixture-stopped");
  });
});
```

- [ ] **Step 2: Run the test and verify it fails**

Run:

```powershell
pnpm --dir web test -- src/lib/DeploymentList.test.ts
```

Expected: FAIL because `DeploymentList.svelte` does not exist.

- [ ] **Step 3: Implement the task list**

Create `web/src/lib/DeploymentList.svelte`:

```svelte
<script lang="ts">
  import type { DeploymentTask } from "./deployment";

  let {
    tasks,
    onstop,
    onremove
  }: {
    tasks: DeploymentTask[];
    onstop: (id: string) => void;
    onremove: (id: string) => void;
  } = $props();

  const running = $derived(tasks.filter((task) => task.status === "RUNNING").length);
  const deploying = $derived(
    tasks.filter((task) => task.status === "QUEUED" || task.status === "DEPLOYING").length
  );
</script>

<section class="deploy-list" aria-labelledby="deployment-list-title">
  <header class="deploy-list-header">
    <div>
      <span>DEPLOYMENTS</span>
      <h1 id="deployment-list-title">Model operations</h1>
    </div>
    <div class="deploy-summary" aria-label="Deployment summary">
      <span>{tasks.length} total</span>
      <span>{running} running</span>
      <span>{deploying} deploying</span>
    </div>
  </header>

  {#if tasks.length === 0}
    <div class="deploy-empty">No simulated deployments. Configure one to begin.</div>
  {:else}
    <div class="deploy-tasks">
      {#each tasks as task (task.id)}
        <article class={`deploy-task is-${task.status.toLowerCase()}`}>
          <header>
            <div>
              <span class="deploy-simulation">SIMULATION</span>
              <h2>{task.modelName}</h2>
            </div>
            <strong>{task.status}</strong>
          </header>
          <dl>
            <div><dt>Runtime</dt><dd>{task.quantization} · {task.contextLength}</dd></div>
            <div><dt>Targets</dt><dd>{task.targets.join(", ")}</dd></div>
            <div><dt>Created</dt><dd>{new Date(task.createdAt).toLocaleTimeString()}</dd></div>
          </dl>
          <div
            class="deploy-progress"
            role="progressbar"
            aria-label={`${task.modelName} deployment progress`}
            aria-valuenow={task.progress}
            aria-valuemin="0"
            aria-valuemax="100"
          >
            <i style={`width:${task.progress}%`}></i>
          </div>
          <footer>
            <span>{task.progress}%</span>
            {#if task.status === "RUNNING" || task.status === "DEPLOYING"}
              <button onclick={() => onstop(task.id)} aria-label={`Stop ${task.modelName}`}>STOP</button>
            {:else if task.status === "STOPPED"}
              <button onclick={() => onremove(task.id)} aria-label={`Remove ${task.modelName}`}>REMOVE</button>
            {/if}
          </footer>
        </article>
      {/each}
    </div>
  {/if}
</section>
```

- [ ] **Step 4: Run the task-list tests**

Run:

```powershell
pnpm --dir web test -- src/lib/DeploymentList.test.ts
```

Expected: 2 tests PASS.

- [ ] **Step 5: Commit the task list**

```powershell
git add web/src/lib/DeploymentList.svelte web/src/lib/DeploymentList.test.ts
git commit -m "feat: add simulated deployment task list"
```

### Task 6: Compose the Route and Manage Task Timers

**Files:**
- Create: `web/src/routes/deploy/+page.svelte`
- Create: `web/src/routes/deploy/page.test.ts`

- [ ] **Step 1: Write the failing route tests**

Create `web/src/routes/deploy/page.test.ts`:

```ts
import { fireEvent, render, screen } from "@testing-library/svelte";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import Page from "./+page.svelte";

const topology = {
  center: { id: "center", hostname: "center", address: "10.0.0.1", online: true },
  nodes: [
    { id: "node-1", hostname: "compute-01", online: true },
    { id: "node-2", hostname: "compute-02", online: true }
  ]
};

const flush = async () => {
  await Promise.resolve();
  await Promise.resolve();
};

describe("deployment route", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.stubGlobal("fetch", vi.fn(() =>
      Promise.resolve({ ok: true, json: () => Promise.resolve(topology) } as Response)
    ));
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });

  it("creates and advances a simulated deployment", async () => {
    render(Page);
    await flush();
    await fireEvent.click(screen.getByRole("button", { name: "Deploy model" }));
    expect(screen.getByText("QUEUED")).toBeInTheDocument();

    await vi.advanceTimersByTimeAsync(500);
    expect(screen.getAllByText("DEPLOYING").length).toBeGreaterThan(0);

    await vi.advanceTimersByTimeAsync(6_000);
    expect(screen.getAllByText("RUNNING").length).toBeGreaterThan(1);
  });

  it("clears active task timers when destroyed", async () => {
    const { unmount } = render(Page);
    await flush();
    await fireEvent.click(screen.getByRole("button", { name: "Deploy model" }));
    expect(vi.getTimerCount()).toBeGreaterThan(0);
    unmount();
    expect(vi.getTimerCount()).toBe(0);
  });
});
```

- [ ] **Step 2: Run the route tests and verify they fail**

Run:

```powershell
pnpm --dir web test -- src/routes/deploy/page.test.ts
```

Expected: FAIL because the route does not exist.

- [ ] **Step 3: Implement route composition and topology loading**

Create `web/src/routes/deploy/+page.svelte`:

```svelte
<script lang="ts">
  import { onMount } from "svelte";

  import DeploymentForm from "$lib/DeploymentForm.svelte";
  import DeploymentList from "$lib/DeploymentList.svelte";
  import PrimaryNav from "$lib/PrimaryNav.svelte";
  import {
    INITIAL_TASKS,
    advanceTask,
    createDeploymentTask,
    onlineNodes,
    type DeploymentDraft,
    type DeploymentTask
  } from "$lib/deployment";
  import type { Node, Topology } from "$lib/types";

  type TopologyState = "loading" | "ready" | "empty" | "error";

  let topologyState: TopologyState = $state("loading");
  let nodes: Node[] = $state([]);
  let tasks: DeploymentTask[] = $state(INITIAL_TASKS.map((task) => ({ ...task })));
  let sequence = 0;
  const timers = new Map<string, ReturnType<typeof setInterval>>();

  function clearTaskTimer(id: string) {
    const timer = timers.get(id);
    if (timer) clearInterval(timer);
    timers.delete(id);
  }

  function deploy(draft: DeploymentDraft) {
    const id = `deployment-${++sequence}`;
    const task = createDeploymentTask(draft, id, new Date().toISOString());
    tasks = [task, ...tasks];
    const timer = setInterval(() => {
      tasks = tasks.map((current) => (current.id === id ? advanceTask(current) : current));
      const current = tasks.find((candidate) => candidate.id === id);
      if (!current || current.status === "RUNNING" || current.status === "STOPPED") {
        clearTaskTimer(id);
      }
    }, 500);
    timers.set(id, timer);
  }

  function stop(id: string) {
    clearTaskTimer(id);
    tasks = tasks.map((task) =>
      task.id === id && task.status !== "STOPPED" ? { ...task, status: "STOPPED" } : task
    );
  }

  function remove(id: string) {
    clearTaskTimer(id);
    tasks = tasks.filter((task) => task.id !== id || task.status !== "STOPPED");
  }

  onMount(() => {
    let cancelled = false;
    void fetch("/api/topology", { headers: { Accept: "application/json" } })
      .then((response) => {
        if (!response.ok) throw new Error(`Topology request failed (${response.status})`);
        return response.json() as Promise<Topology>;
      })
      .then((snapshot) => {
        if (cancelled) return;
        nodes = onlineNodes(snapshot.nodes);
        topologyState = nodes.length > 0 ? "ready" : "empty";
      })
      .catch(() => {
        if (!cancelled) topologyState = "error";
      });

    return () => {
      cancelled = true;
      for (const timer of timers.values()) clearInterval(timer);
      timers.clear();
    };
  });
</script>

<div class="deploy-shell">
  <header class="app-header">
    <a class="brand" href="/" aria-label="exo topology home">
      <span class="brand-glyph">✣</span>
      <span><strong>exo</strong><small>TOPOLOGY</small></span>
    </a>
    <PrimaryNav active="deploy" />
    <div class="deploy-header-state"><i></i> FRONTEND SIMULATION</div>
  </header>

  <main class="deploy-main">
    <section class="deploy-panel" aria-label="New model deployment">
      <DeploymentForm {nodes} {topologyState} onsubmit={deploy} />
    </section>
    <section class="deploy-panel">
      <DeploymentList {tasks} onstop={stop} onremove={remove} />
    </section>
  </main>
</div>
```

- [ ] **Step 4: Run route tests, all tests, and type checks**

Run:

```powershell
pnpm --dir web test -- src/routes/deploy/page.test.ts
pnpm --dir web test
pnpm --dir web check
```

Expected: route tests pass, all frontend tests pass, and `svelte-check` reports 0 errors.

- [ ] **Step 5: Commit the route**

```powershell
git add web/src/routes/deploy/+page.svelte web/src/routes/deploy/page.test.ts
git commit -m "feat: add model deployment console route"
```

### Task 7: Apply Exo Styling and Perform Final Verification

**Files:**
- Modify: `web/src/app.css`
- Modify: `web/src/lib/PrimaryNav.svelte`
- Modify: `web/src/lib/DeploymentForm.svelte`
- Modify: `web/src/lib/DeploymentList.svelte`
- Modify: `web/src/routes/deploy/+page.svelte`

- [ ] **Step 1: Add shared navigation styles**

Append:

```css
.primary-nav { display: flex; align-self: stretch; margin-left: 26px; }
.primary-nav a {
  display: grid;
  place-items: center;
  position: relative;
  padding: 0 15px;
  color: #777d7c;
  text-decoration: none;
  text-transform: uppercase;
  font-size: 9px;
  font-weight: 700;
  letter-spacing: .16em;
  border-left: 1px solid #252928;
}
.primary-nav a:last-child { border-right: 1px solid #252928; }
.primary-nav a:hover { color: #d9ddda; }
.primary-nav a[aria-current="page"] { color: var(--yellow); }
.primary-nav a[aria-current="page"]::after {
  content: "";
  position: absolute;
  left: 14px;
  right: 14px;
  bottom: 0;
  height: 2px;
  background: var(--yellow);
}
```

- [ ] **Step 2: Add deployment console styles**

Append:

```css
.deploy-shell { min-height: 100vh; background: var(--bg); color: var(--text); }
.deploy-main {
  display: grid;
  grid-template-columns: minmax(300px, 38%) minmax(0, 1fr);
  gap: 18px;
  min-height: calc(100vh - 72px);
  padding: 18px;
}
.deploy-panel { border: 1px solid var(--line); background: rgba(10, 12, 12, .94); }
.deploy-form { display: grid; gap: 16px; padding: 18px; }
.deploy-form label, .deploy-form fieldset { display: grid; gap: 7px; }
.deploy-form label > span, .deploy-form legend, .deploy-kicker, .deploy-list-header > div > span {
  color: #858b89;
  font-size: 9px;
  font-weight: 700;
  letter-spacing: .14em;
  text-transform: uppercase;
}
.deploy-kicker { display: flex; justify-content: space-between; }
.deploy-kicker b, .deploy-simulation { color: var(--yellow); }
.deploy-form select {
  width: 100%;
  border: 1px solid #363b39;
  border-radius: 0;
  background: #0c0e0e;
  color: var(--text);
  padding: 10px;
}
.deploy-form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.deploy-form fieldset { grid-template-columns: 1fr 1fr; margin: 0; border: 1px solid #303533; padding: 12px; }
.deploy-form fieldset legend { padding: 0 5px; }
.deploy-form fieldset label, .deploy-targets label { display: flex; align-items: center; gap: 8px; }
.deploy-targets { min-height: 80px; border: 1px solid #2d3230; padding: 12px; }
.deploy-targets p { margin: 0; color: #9ca29f; font-size: 11px; }
.deploy-error { color: #c4a66c !important; }
.deploy-hint { margin-top: 9px !important; }
.deploy-estimate { display: flex; align-items: end; justify-content: space-between; border-top: 1px solid #303533; padding-top: 12px; }
.deploy-estimate span { color: #858b89; font-size: 10px; }
.deploy-estimate strong { color: var(--yellow); font-size: 20px; }
.deploy-submit {
  border: 1px solid var(--yellow);
  background: var(--yellow);
  color: #10110d;
  padding: 12px;
  cursor: pointer;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: .14em;
  text-transform: uppercase;
}
.deploy-submit:disabled { border-color: #3b3f3d; background: #252826; color: #686d6b; cursor: not-allowed; }
.deploy-list { padding: 18px; }
.deploy-list-header { display: flex; align-items: end; justify-content: space-between; gap: 18px; border-bottom: 1px solid #303533; padding-bottom: 14px; }
.deploy-list-header h1 { margin: 4px 0 0; font-size: 20px; }
.deploy-summary { display: flex; gap: 8px; }
.deploy-summary span { border: 1px solid #343937; padding: 7px 9px; color: #a8aeab; font-size: 9px; text-transform: uppercase; }
.deploy-tasks { display: grid; gap: 10px; padding-top: 14px; }
.deploy-task { border-left: 3px solid #62686a; padding: 14px; background: #0d0f0f; }
.deploy-task.is-running { border-left-color: var(--green); }
.deploy-task.is-deploying, .deploy-task.is-queued { border-left-color: var(--yellow); }
.deploy-task > header, .deploy-task > footer { display: flex; align-items: center; justify-content: space-between; gap: 14px; }
.deploy-task h2 { margin: 4px 0 0; font-size: 14px; }
.deploy-task header > strong { font-size: 10px; letter-spacing: .12em; }
.deploy-task.is-running header > strong { color: var(--green); }
.deploy-task.is-deploying header > strong, .deploy-task.is-queued header > strong { color: var(--yellow); }
.deploy-simulation { font-size: 8px; letter-spacing: .12em; }
.deploy-task dl { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; margin: 14px 0; }
.deploy-task dl div { min-width: 0; }
.deploy-task dt { color: #707673; font-size: 8px; letter-spacing: .12em; text-transform: uppercase; }
.deploy-task dd { overflow: hidden; margin: 5px 0 0; color: #b7bcb9; font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
.deploy-progress { height: 3px; background: #252a28; overflow: hidden; }
.deploy-progress > i { display: block; height: 100%; background: var(--yellow); }
.deploy-task > footer { margin-top: 9px; color: #797f7c; font-size: 9px; }
.deploy-task button { border: 1px solid #3d4340; background: transparent; padding: 6px 10px; cursor: pointer; font-size: 9px; }
.deploy-task button:hover { border-color: var(--yellow); color: var(--yellow); }
.deploy-empty { padding: 60px 20px; color: #737976; text-align: center; }
.deploy-header-state { margin-left: auto; color: #8d938f; font-size: 9px; letter-spacing: .12em; }
.deploy-header-state i { display: inline-block; width: 6px; height: 6px; margin-right: 7px; background: var(--yellow); }
```

Use existing color variables; do not introduce gradients, glass effects, or a second design system.

- [ ] **Step 3: Add responsive and reduced-motion rules**

Append:

```css
@media (max-width: 860px) {
  .primary-nav { margin-left: 12px; }
  .primary-nav a { padding: 0 9px; }
  .deploy-main { grid-template-columns: 1fr; }
}

@media (max-width: 560px) {
  .app-header { flex-wrap: wrap; height: auto; min-height: 62px; padding-block: 8px; }
  .primary-nav { order: 3; width: 100%; height: 36px; margin: 8px 0 0; }
  .primary-nav a { flex: 1; border-top: 1px solid #252928; }
  .deploy-header-state { font-size: 8px; }
  .deploy-main { padding: 10px; }
  .deploy-form-grid, .deploy-task dl { grid-template-columns: 1fr; }
  .deploy-list-header { align-items: start; flex-direction: column; }
  .deploy-summary { width: 100%; }
  .deploy-summary span { flex: 1; text-align: center; }
  .deploy-task dd { white-space: normal; }
}

@media (prefers-reduced-motion: reduce) {
  .primary-nav a, .deploy-task, .deploy-submit { transition: none !important; }
}
```

- [ ] **Step 4: Run the complete verification gate**

Run:

```powershell
pnpm --dir web test
pnpm --dir web check
pnpm --dir web build
git diff --check
```

Expected: all tests pass, `svelte-check` reports 0 errors, Vite produces the static build, and Git reports no whitespace errors.

If Go is available, also run:

```powershell
go test ./...
```

Expected: all Go tests pass. If Go is unavailable, record that environmental limitation without claiming Go verification.

- [ ] **Step 5: Inspect the page in the browser**

Start the built or development server, open `/` and `/deploy`, and verify:

- both navigation links work and indicate the active page;
- desktop shows the 38/62 split;
- manual placement requires a checked online node;
- deployment progress reaches `RUNNING`;
- `STOP` and `REMOVE` work;
- error and empty states disable deployment;
- a narrow viewport stacks the panels without horizontal scrolling;
- focus indicators and text status are visible.

- [ ] **Step 6: Commit final styling**

```powershell
git add web/src/app.css web/src/lib/PrimaryNav.svelte web/src/lib/DeploymentForm.svelte web/src/lib/DeploymentList.svelte web/src/routes/deploy/+page.svelte
git commit -m "style: finish model deployment console"
```
