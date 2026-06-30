# Model Deployment Console Design

## Goal

Add a frontend-only model deployment console to the existing Exo Topology Demo. The page demonstrates how model deployment could be configured and monitored without starting downloads, allocating resources, invoking inference runtimes, or adding backend deployment APIs.

The page must make its simulated nature explicit. It may read the existing topology API to populate node choices, but every deployment action and task transition remains local to the browser and resets when the page reloads.

## Scope

Included:

- a new `/deploy` route;
- navigation between the existing topology page and the deployment console;
- a deployment form with static model and runtime choices;
- automatic and manual node placement modes;
- node choices populated from `GET /api/topology`;
- an in-memory simulated deployment list;
- simulated task progress, stop, and remove interactions;
- responsive desktop and mobile layouts;
- component and interaction tests.

Excluded:

- new Go endpoints or changes to the existing API contract;
- model downloads or runtime installation;
- real scheduling or resource allocation;
- persistent deployment state;
- inference endpoints;
- authentication, authorization, or deployment audit logs.

## User Experience

### Navigation

The shared header exposes two primary destinations:

- `TOPOLOGY` links to `/`;
- `MODEL DEPLOY` links to `/deploy`.

The active destination uses the existing neon-yellow accent and remains visible without overwhelming the brand or cluster status.

### Page Layout

The deployment console uses the approved two-column operator layout:

- the left column occupies approximately 38 percent and contains the new deployment form;
- the right column occupies approximately 62 percent and contains deployment summaries and task cards;
- on narrow screens, the columns stack with the form first and task list second.

The page follows the existing near-black grid, monospace typography, thin borders, neon-yellow primary accent, green live state, and muted gray stopped state. It avoids introducing a separate card-heavy or corporate-admin visual language.

## Deployment Form

The form provides static demonstration options:

- Model:
  - `Qwen 2.5 32B`
  - `Llama 3.1 8B`
  - `DeepSeek-R1 Distill Qwen 14B`
- Quantization:
  - `4-bit`
  - `8-bit`
  - `FP16`
- Context length:
  - `4K`
  - `8K`
  - `16K`
  - `32K`
- Placement:
  - `Automatic`
  - `Manual`

The selected model and quantization determine a static estimated-memory label. This value is explanatory only and is not a scheduler constraint.

Automatic placement selects all currently online compute nodes for the simulated task. Manual placement reveals an accessible multi-select node list and requires at least one online node to be selected.

The form displays:

- estimated memory;
- selected or available online-node count;
- a persistent `SIMULATION ONLY` notice;
- an inline validation message when deployment cannot begin.

The deployment button is disabled when topology loading has completed with no online nodes. In manual mode it is also disabled until at least one node is selected.

## Topology Data

The deployment page performs a single read from `GET /api/topology` when it mounts. It does not need the SSE stream because deployment target availability is only a setup aid for this frontend demonstration.

Data states:

- loading: show a compact scanning state in the node section;
- success: expose online, non-center compute nodes;
- empty: explain that an online compute node is required and disable deployment;
- error: keep the rest of the console usable, mark node discovery unavailable, and disable deployment.

No fallback nodes are invented when the topology request fails. This keeps the distinction between real topology inventory and simulated deployment tasks clear.

## Simulated Deployment State

The page starts with three static example tasks:

- one `RUNNING` task;
- one `DEPLOYING` task with visible progress;
- one `STOPPED` task.

Submitting the form prepends a new task to the list. The task contains:

- a generated browser-local ID;
- model name;
- quantization;
- context length;
- placement mode;
- target node names;
- progress percentage;
- status;
- creation timestamp;
- a `simulated` marker.

New tasks transition locally:

1. `QUEUED` immediately after submission;
2. `DEPLOYING` after a short delay;
3. increasing progress while deploying;
4. `RUNNING` when progress reaches 100 percent.

Task state is held only in Svelte component state. Reloading the page restores the three predefined examples.

### Task Actions

- `RUNNING` and `DEPLOYING` tasks provide `STOP`.
- Stopping a task cancels its pending timers and changes it to `STOPPED`.
- `STOPPED` tasks provide `REMOVE`.
- Removing a task deletes it from the browser-local list.

Every task card displays a `SIMULATION` label so users cannot confuse the list with real cluster state.

## Component Boundaries

### Shared Header Navigation

A small shared `PrimaryNav` component renders the two route links and active-route styling. Both the existing topology header and the new deployment header use this component; their page-specific status and action controls remain in their routes.

### `DeploymentForm`

Responsibilities:

- own editable form values;
- render model, quantization, context, and placement controls;
- render manual node selection;
- calculate display-only memory estimates;
- validate the current selection;
- emit a complete deployment draft.

It does not own task progress or timers.

### `DeploymentList`

Responsibilities:

- render task summaries and status-specific controls;
- emit stop and remove actions;
- present the empty state if every task is removed.

It does not mutate tasks directly.

### Deployment Route

Responsibilities:

- load topology data;
- own the task array;
- create simulated tasks;
- own progress timers and transitions;
- cancel all timers when the route is destroyed;
- connect form and list events.

### Types and Fixtures

Deployment-specific types and static model/task fixtures live in a focused library module. Keeping fixtures outside the route makes the state transitions testable without coupling them to markup.

## Accessibility and Responsive Behavior

- All form controls have visible labels.
- Placement mode uses native radio controls or an equivalent keyboard-accessible group.
- Manual node choices use native checkboxes.
- Task actions have explicit accessible names containing the model name.
- Status is conveyed through text as well as color.
- Focus styles follow the existing yellow-accent treatment.
- Reduced-motion preferences disable decorative transitions; task progress still advances because it communicates state rather than decoration.
- At mobile widths, the form and task list stack without horizontal scrolling.

## Error Handling

- A failed topology request produces a local node-discovery error and disables submission.
- Empty online-node inventory produces an actionable empty state rather than silently creating a task.
- Invalid manual placement keeps focus within the form and displays an inline message.
- Each valid submit event creates exactly one task. A later click intentionally creates another independent simulated task.
- Stopping or removing a task cancels timers associated with that task.
- Destroying the route cancels every active timer.

## Testing

Unit and component tests cover:

- static memory-estimate lookup;
- form defaults and model option rendering;
- switching between automatic and manual placement;
- manual placement validation;
- disabled deployment when topology is empty or unavailable;
- creation of a simulated task from valid form data;
- `QUEUED` to `DEPLOYING` to `RUNNING` transitions with fake timers;
- stopping an active task and canceling its progress;
- removing a stopped task;
- cleanup of timers when the route is destroyed;
- navigation links and active-route styling.

Pure task transitions and estimate lookups are tested without a DOM. Svelte interaction tests use Testing Library with a DOM test environment so validation, controls, and emitted actions are exercised through user-visible behavior.

The existing frontend test and type-check commands remain the verification gate:

```bash
pnpm --dir web test
pnpm --dir web check
pnpm --dir web build
```

The implementation does not require Go changes, but `go test ./...` remains a regression check when a Go toolchain is available.

## Success Criteria

- `/deploy` is reachable from the existing interface and visually belongs to the same product.
- A user can configure automatic or manual placement using currently online topology nodes.
- Submitting creates a clearly simulated task and visibly advances it to `RUNNING`.
- A user can stop and remove simulated tasks.
- No deployment request, model download, or persistent write occurs.
- Empty and failed topology states are understandable and do not produce fake target nodes.
- The page is keyboard-operable and usable at desktop and mobile widths.
