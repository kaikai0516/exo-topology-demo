<script lang="ts">
  import { onMount } from "svelte";

  import {
    canStartDeployment,
    createDeploymentTask,
    type DeploymentStrategy,
    type DeploymentTask
  } from "$lib/deploy";
  import PrimaryNav from "$lib/PrimaryNav.svelte";
  import type { Node, Topology } from "$lib/types";

  const models = ["Qwen 2.5 32B", "Llama 3.1 8B", "DeepSeek-R1 14B"];
  const quantizations = ["4-bit", "8-bit", "FP16"];
  const contexts = ["4K", "8K", "16K", "32K"];

  let model = $state(models[0]);
  let quantization = $state(quantizations[0]);
  let context = $state(contexts[1]);
  let strategy: DeploymentStrategy = $state("auto");
  let nodes: Node[] = $state([]);
  let selectedNodeIds: string[] = $state([]);
  let loading = $state(true);
  let loadError = $state("");
  let tasks: DeploymentTask[] = $state([]);
  let nextTaskId = 1;
  const timers = new Map<number, ReturnType<typeof setTimeout>>();

  const canDeploy = $derived(canStartDeployment({ loading, loadError, nodes, strategy, selectedNodeIds }));

  function toggleNode(nodeId: string) {
    selectedNodeIds = selectedNodeIds.includes(nodeId)
      ? selectedNodeIds.filter((id) => id !== nodeId)
      : [...selectedNodeIds, nodeId];
  }

  function deploy() {
    if (!canDeploy) return;

    const task = createDeploymentTask({
      id: nextTaskId++,
      model,
      quantization,
      context,
      strategy,
      nodes,
      selectedNodeIds
    });

    tasks = [task, ...tasks];
    const timer = setTimeout(() => {
      tasks = tasks.map((item) => (item.id === task.id ? { ...item, status: "RUNNING" } : item));
      timers.delete(task.id);
    }, 1_800);
    timers.set(task.id, timer);
  }

  function stop(taskId: number) {
    const timer = timers.get(taskId);
    if (timer) {
      clearTimeout(timer);
      timers.delete(taskId);
    }
    tasks = tasks.map((task) => (task.id === taskId ? { ...task, status: "STOPPED" } : task));
  }

  function remove(taskId: number) {
    tasks = tasks.filter((task) => task.id !== taskId);
  }

  onMount(() => {
    const controller = new AbortController();

    void fetch("/api/topology", {
      headers: { Accept: "application/json" },
      signal: controller.signal
    })
      .then(async (response) => {
        if (!response.ok) throw new Error(`Topology request failed (${response.status})`);
        const topology = (await response.json()) as Topology;
        nodes = topology.nodes.filter((node) => node.online);
      })
      .catch((error: unknown) => {
        if (error instanceof DOMException && error.name === "AbortError") return;
        loadError = "Unable to load online nodes.";
      })
      .finally(() => {
        if (!controller.signal.aborted) loading = false;
      });

    return () => {
      controller.abort();
      for (const timer of timers.values()) clearTimeout(timer);
      timers.clear();
    };
  });
</script>

<svelte:head>
  <title>Model deploy · exo</title>
</svelte:head>

<div class="app-shell">
  <header class="app-header deploy-header">
    <a class="brand" href="/" aria-label="exo topology home">
      <span class="brand-glyph">✦</span>
      <span><strong>exo</strong><small>MODEL CONTROL</small></span>
    </a>
    <PrimaryNav />
    <span class="simulation-badge">SIMULATION ONLY</span>
  </header>

  <main class="deploy-page">
    <section class="deploy-intro">
      <div>
        <span class="eyebrow">MODEL CONTROL / LOCAL DEMO</span>
        <h1>Deploy a model</h1>
        <p>Configure a simulated workload for the nodes currently online in your exo cluster.</p>
      </div>
      <span class="simulation-note">NO BACKEND CHANGES</span>
    </section>

    <div class="deploy-grid">
      <section class="deploy-card" aria-labelledby="configuration-title">
        <div class="deploy-card-heading">
          <span>01</span>
          <div><h2 id="configuration-title">CONFIGURATION</h2><small>WORKLOAD PROFILE</small></div>
        </div>

        <div class="deploy-fields">
          <label>
            <span>MODEL</span>
            <select bind:value={model}>
              {#each models as option}<option value={option}>{option}</option>{/each}
            </select>
          </label>
          <label>
            <span>QUANTIZATION</span>
            <select bind:value={quantization}>
              {#each quantizations as option}<option value={option}>{option}</option>{/each}
            </select>
          </label>
          <label>
            <span>CONTEXT</span>
            <select bind:value={context}>
              {#each contexts as option}<option value={option}>{option}</option>{/each}
            </select>
          </label>

          <fieldset>
            <legend>TARGET STRATEGY</legend>
            <div class="strategy-options">
              <label><input type="radio" bind:group={strategy} value="auto" /> AUTO</label>
              <label><input type="radio" bind:group={strategy} value="manual" /> MANUAL</label>
            </div>
          </fieldset>

          {#if strategy === "manual"}
            <fieldset class="node-picker">
              <legend>ONLINE NODES</legend>
              {#if loading}
                <p class="deploy-muted">Loading topology…</p>
              {:else if nodes.length === 0}
                <p class="deploy-muted">No online nodes available.</p>
              {:else}
                {#each nodes as node}
                  <label>
                    <input
                      type="checkbox"
                      checked={selectedNodeIds.includes(node.id)}
                      onchange={() => toggleNode(node.id)}
                    />
                    <span><strong>{node.hostname}</strong><small>{node.id}</small></span>
                  </label>
                {/each}
              {/if}
            </fieldset>
          {/if}
        </div>

        {#if loadError}<p class="deploy-error">{loadError}</p>{/if}
        <button class="deploy-button" onclick={deploy} disabled={!canDeploy}>
          DEPLOY <span>SIMULATED</span>
        </button>
      </section>

      <section class="deploy-card" aria-labelledby="tasks-title">
        <div class="deploy-card-heading">
          <span>02</span>
          <div><h2 id="tasks-title">DEPLOYMENT TASKS</h2><small>LOCAL SESSION</small></div>
        </div>

        {#if tasks.length === 0}
          <div class="task-empty">
            <span>∅</span>
            <p>No simulated deployments yet.</p>
            <small>Configure a workload and press DEPLOY.</small>
          </div>
        {:else}
          <div class="task-list">
            {#each tasks as task (task.id)}
              <article class="task-card">
                <div class="task-topline">
                  <strong>{task.model}</strong>
                  <span class:running={task.status === "RUNNING"} class:stopped={task.status === "STOPPED"}>
                    {task.status}
                  </span>
                </div>
                <dl>
                  <div><dt>PROFILE</dt><dd>{task.quantization} / {task.context}</dd></div>
                  <div><dt>TARGET</dt><dd>{task.strategy.toUpperCase()} / {task.nodes.length} NODE(S)</dd></div>
                  <div class="wide"><dt>NODES</dt><dd>{task.nodes.join(", ")}</dd></div>
                </dl>
                {#if task.status !== "STOPPED"}
                  <button class="task-action" onclick={() => stop(task.id)}>STOP</button>
                {:else}
                  <button class="task-action remove" onclick={() => remove(task.id)}>REMOVE</button>
                {/if}
              </article>
            {/each}
          </div>
        {/if}
      </section>
    </div>
  </main>
</div>
