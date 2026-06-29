# Exo Topology Demo Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a single-center Linux topology demo where compute servers join with one curl command and appear in an exo-inspired live hardware graph.

**Architecture:** A Go center keeps node snapshots in memory, serves JSON/SSE APIs, generated installation assets, and an embedded Svelte dashboard. A Go Linux Agent collects static and dynamic hardware details and posts heartbeats every five seconds. The browser fetches one complete topology snapshot and then consumes complete snapshots over SSE.

**Tech Stack:** Go 1.24 standard library, Svelte 5, TypeScript, D3 7, Vite, Vitest.

---

## File Structure

```text
cmd/demo-server/main.go             center CLI and startup output
cmd/demo-agent/main.go              agent CLI and heartbeat loop
internal/model/model.go             shared JSON contracts
internal/cluster/store.go           in-memory node state and subscriptions
internal/cluster/store_test.go
internal/network/address.go         advertised IP and free-port listener
internal/network/address_test.go
internal/server/server.go           routes, static content, SSE
internal/server/server_test.go
internal/server/installer.go         generated join script
internal/server/installer_test.go
internal/agent/collector.go          host inventory orchestration
internal/agent/linux.go              Linux CPU/memory/disk/network collectors
internal/agent/gpu.go                NVIDIA/AMD/lspci parsers
internal/agent/gpu_test.go
internal/agent/reporter.go           heartbeat HTTP client
internal/webui/embed.go              embedded frontend build
internal/webui/placeholder/index.html fallback before frontend build
web/src/lib/types.ts                frontend API types
web/src/lib/topology.ts             graph and summary transforms
web/src/lib/topology.test.ts
web/src/lib/api.ts                  snapshot/SSE client
web/src/lib/TopologyGraph.svelte    responsive D3/SVG graph
web/src/lib/NodeDrawer.svelte       hardware detail panel
web/src/lib/AddNodeModal.svelte     join command modal
web/src/routes/+page.svelte         dashboard composition
web/src/routes/+layout.svelte       global shell
web/src/app.css                     exo-inspired visual system
web/package.json
web/svelte.config.js
web/vite.config.ts
web/tsconfig.json
scripts/build-release.ps1           Windows development release build
scripts/build-release.sh            Linux release build
README.md                           demo deployment and warning
```

### Task 1: Shared model and in-memory cluster state

**Files:**
- Create: `go.mod`
- Create: `internal/model/model.go`
- Create: `internal/cluster/store.go`
- Test: `internal/cluster/store_test.go`

- [ ] **Step 1: Create the module and write failing store tests**

```go
func TestHeartbeatCreatesAndReplacesNode(t *testing.T) {
    now := time.Unix(100, 0)
    store := NewStore(func() time.Time { return now })
    store.Heartbeat(model.Node{ID: "node-1", Hostname: "first"})
    store.Heartbeat(model.Node{ID: "node-1", Hostname: "updated"})
    got := store.Snapshot()
    if len(got.Nodes) != 1 || got.Nodes[0].Hostname != "updated" {
        t.Fatalf("unexpected snapshot: %#v", got)
    }
}

func TestSnapshotMarksStaleNodeOffline(t *testing.T) {
    now := time.Unix(100, 0)
    store := NewStore(func() time.Time { return now })
    store.Heartbeat(model.Node{ID: "node-1"})
    now = now.Add(16 * time.Second)
    if store.Snapshot().Nodes[0].Online {
        t.Fatal("stale node must be offline")
    }
}
```

- [ ] **Step 2: Run the tests and verify failure**

Run: `go test ./internal/cluster -v`

Expected: compilation fails because `NewStore` and shared models do not exist.

- [ ] **Step 3: Implement JSON contracts and the synchronized store**

Define `GPU`, `Node`, `Center`, and `Topology` in `internal/model/model.go`. `Node` includes identity, address, OS, CPU, memory, disk, GPUs, `LastSeen`, and computed `Online`. Implement `Heartbeat`, `Snapshot`, `Subscribe`, and non-blocking `broadcast` in `Store`. A subscriber channel has capacity one; replace a queued stale snapshot with the newest snapshot.

```go
const offlineAfter = 15 * time.Second

func (s *Store) Heartbeat(node model.Node) {
    s.mu.Lock()
    node.LastSeen = s.now().UTC()
    s.nodes[node.ID] = node
    snapshot := s.snapshotLocked()
    s.mu.Unlock()
    s.broadcast(snapshot)
}
```

- [ ] **Step 4: Run store tests**

Run: `go test ./internal/cluster -v`

Expected: all store tests pass, including replacement, offline state, and subscriber delivery.

- [ ] **Step 5: Commit**

```bash
git add go.mod internal/model internal/cluster
git commit -m "feat: add cluster state model"
```

### Task 2: Address selection and center HTTP API

**Files:**
- Create: `internal/network/address.go`
- Test: `internal/network/address_test.go`
- Create: `internal/server/server.go`
- Create: `internal/server/installer.go`
- Test: `internal/server/server_test.go`
- Test: `internal/server/installer_test.go`
- Create: `cmd/demo-server/main.go`
- Create: `internal/webui/embed.go`
- Create: `internal/webui/placeholder/index.html`

- [ ] **Step 1: Write failing tests for address selection, heartbeat, topology, SSE, and installer**

Use injectable interface enumeration and dial functions. Assert private non-loopback IPv4 preference and fallback behavior. In `server_test.go`, post a heartbeat and assert `GET /api/topology` returns it. Open `/api/events`, post another heartbeat, and assert an SSE `data:` frame arrives. In `installer_test.go`, assert the generated script contains the exact center URL, architecture switch, binary path, and systemd unit.

```go
req := httptest.NewRequest(http.MethodPost, "/api/heartbeat",
    strings.NewReader(`{"id":"n1","hostname":"gpu-01"}`))
req.Header.Set("Content-Type", "application/json")
rec := httptest.NewRecorder()
handler.ServeHTTP(rec, req)
if rec.Code != http.StatusNoContent { t.Fatalf("status=%d", rec.Code) }
```

- [ ] **Step 2: Run tests and verify failure**

Run: `go test ./internal/network ./internal/server -v`

Expected: compilation fails because address and HTTP packages do not exist.

- [ ] **Step 3: Implement address selection and routes**

Implement:

- `network.Listen(host string, port int) (net.Listener, error)` with port `0`.
- `network.AdvertisedIP(override string) (net.IP, error)`.
- Body limit of 1 MiB for heartbeat JSON.
- `GET /healthz`, `GET /api/topology`, `POST /api/heartbeat`, `GET /api/events`, `GET /join.sh`, and agent download routes.
- SSE headers, initial snapshot, keepalive every ten seconds, and cancellation on request close.
- Static fallback through `webui.Handler()`.

```go
w.Header().Set("Content-Type", "text/event-stream")
w.Header().Set("Cache-Control", "no-cache")
fmt.Fprintf(w, "data: %s\n\n", encoded)
flusher.Flush()
```

- [ ] **Step 4: Implement center CLI**

Parse `--host`, `--port`, and `--demo-nodes`. Start the listener before printing URLs so the printed port is authoritative. Populate deterministic sample nodes when requested.

- [ ] **Step 5: Run API tests**

Run: `go test ./internal/network ./internal/server ./cmd/demo-server -v`

Expected: all tests pass.

- [ ] **Step 6: Commit**

```bash
git add cmd/demo-server internal/network internal/server internal/webui
git commit -m "feat: add center topology API"
```

### Task 3: Linux inventory and NVIDIA/AMD GPU collection

**Files:**
- Create: `internal/agent/collector.go`
- Create: `internal/agent/linux.go`
- Create: `internal/agent/gpu.go`
- Test: `internal/agent/gpu_test.go`

- [ ] **Step 1: Write failing parser tests**

Cover:

- CSV output from `nvidia-smi --query-gpu=name,memory.total,memory.used,utilization.gpu,temperature.gpu`.
- JSON output from `rocm-smi --showproductname --showmeminfo vram --showuse --showtemp --json`.
- `lspci` fallback lines containing NVIDIA, AMD, or ATI display controllers.
- Missing numeric values.

```go
func TestParseNVIDIA(t *testing.T) {
    got, err := parseNVIDIA("NVIDIA A100-SXM4-80GB, 81920, 1024, 42, 61\n")
    if err != nil || got[0].Vendor != "NVIDIA" || got[0].MemoryTotalBytes != 81920*1024*1024 {
        t.Fatalf("unexpected GPUs: %#v, %v", got, err)
    }
}
```

- [ ] **Step 2: Run tests and verify failure**

Run: `go test ./internal/agent -run 'GPU|NVIDIA|AMD|LSPCI' -v`

Expected: compilation fails because GPU parsers do not exist.

- [ ] **Step 3: Implement focused Linux collectors**

Use `/proc/cpuinfo`, `/proc/meminfo`, `syscall.Statfs`, `os-release`, `net.Interfaces`, and `/etc/machine-id`. Commands run with a two-second context timeout. GPU collection tries NVIDIA, then AMD, then `lspci`, and merges results without duplicating devices.

AMD JSON parsing must tolerate ROCm keys that vary by card by normalizing key names and accepting numeric prefixes. Missing metrics remain zero with pointer/availability flags in the API model.

- [ ] **Step 4: Run agent tests**

Run: `go test ./internal/agent -v`

Expected: NVIDIA, AMD, and fallback parser tests pass.

- [ ] **Step 5: Commit**

```bash
git add internal/agent
git commit -m "feat: collect linux and gpu inventory"
```

### Task 4: Agent heartbeat process and generated installation

**Files:**
- Create: `internal/agent/reporter.go`
- Create: `internal/agent/reporter_test.go`
- Create: `cmd/demo-agent/main.go`
- Modify: `internal/server/installer.go`
- Modify: `internal/server/installer_test.go`

- [ ] **Step 1: Write failing reporter tests**

Start an `httptest.Server`, invoke `Reporter.Send`, and assert method, path, JSON body, User-Agent, and non-2xx error behavior. Test that `Run` sends immediately before waiting for the five-second ticker by canceling after the first received request.

- [ ] **Step 2: Run reporter tests and verify failure**

Run: `go test ./internal/agent -run Reporter -v`

Expected: compilation fails because `Reporter` does not exist.

- [ ] **Step 3: Implement reporter and Agent CLI**

`Reporter.Run(ctx)` recollects dynamic inventory for each heartbeat, uses a ten-second HTTP timeout, and retries after five seconds. `cmd/demo-agent` requires `--server`, logs collection/post errors, and exits only for invalid configuration or cancellation.

- [ ] **Step 4: Finalize generated systemd installer**

The service executes:

```ini
ExecStart=/usr/local/bin/exo-demo-agent --server http://10.0.0.8:43127
Restart=always
RestartSec=5
```

The generated shell script uses `set -eu`, validates root and architecture, downloads to a temporary file, installs mode `0755`, runs `systemctl daemon-reload`, and enables the service.

- [ ] **Step 5: Run agent and installer tests**

Run: `go test ./internal/agent ./internal/server -v`

Expected: all tests pass.

- [ ] **Step 6: Commit**

```bash
git add cmd/demo-agent internal/agent internal/server
git commit -m "feat: add heartbeat agent installer"
```

### Task 5: Svelte application, API types, and topology transforms

**Files:**
- Create: `web/package.json`
- Create: `web/svelte.config.js`
- Create: `web/vite.config.ts`
- Create: `web/tsconfig.json`
- Create: `web/src/app.html`
- Create: `web/src/lib/types.ts`
- Create: `web/src/lib/topology.ts`
- Test: `web/src/lib/topology.test.ts`
- Create: `web/src/lib/api.ts`

- [ ] **Step 1: Scaffold the static Svelte application**

Use `@sveltejs/adapter-static`, hash-free single-page fallback, relative assets, Tailwind-free hand-written CSS, D3, and Vitest. Add scripts `check`, `test`, and `build`.

- [ ] **Step 2: Write failing topology transform tests**

Assert:

- Center becomes the first graph node.
- Every compute node gets exactly one center edge.
- Summary counts only online nodes for online count but totals all current hardware.
- NVIDIA and AMD memory are aggregated identically.
- Missing GPU metrics do not produce `NaN`.

```ts
expect(buildGraph(snapshot).links).toEqual([
  { source: "center", target: "node-1" }
]);
expect(summarize(snapshot).gpuCount).toBe(2);
```

- [ ] **Step 3: Run frontend tests and verify failure**

Run: `pnpm --dir web test`

Expected: tests fail because transforms do not exist.

- [ ] **Step 4: Implement types, transforms, and resilient API client**

`connectTopology(onSnapshot, onConnection)` performs an initial fetch, opens `EventSource("/api/events")`, reports connection state, and returns a cleanup function. JSON contracts exactly mirror Go JSON field names.

- [ ] **Step 5: Run frontend tests and checks**

Run: `pnpm --dir web test`

Run: `pnpm --dir web check`

Expected: tests pass and Svelte reports zero errors.

- [ ] **Step 6: Commit**

```bash
git add web
git commit -m "feat: add dashboard data layer"
```

### Task 6: Exo-inspired topology-first dashboard

**Files:**
- Create: `web/src/app.css`
- Create: `web/src/routes/+layout.svelte`
- Create: `web/src/routes/+page.svelte`
- Create: `web/src/lib/TopologyGraph.svelte`
- Create: `web/src/lib/NodeDrawer.svelte`
- Create: `web/src/lib/AddNodeModal.svelte`

- [ ] **Step 1: Implement the visual system and dashboard shell**

Define neutral dark tokens, yellow accent, green online, gray offline, grid background, subtle scanlines, focus states, responsive metric strip, header connection badge, and empty state. Do not use unsanitized `{@html}`.

- [ ] **Step 2: Implement topology SVG**

Use D3 only for radial positions and link paths; let Svelte own DOM rendering. Center is fixed at `(width/2, height/2)`. Compute nodes use a deterministic angle based on sorted node IDs. Animate online links with dashed flow. Recompute with `ResizeObserver`.

- [ ] **Step 3: Implement node detail and join interactions**

Clicking a node opens a right drawer on desktop and bottom sheet on mobile. The Add Node modal fetches no extra state; it derives `curl -fsSL ${location.origin}/join.sh | sudo bash` and copies it through `navigator.clipboard`.

- [ ] **Step 4: Run frontend verification**

Run: `pnpm --dir web test`

Run: `pnpm --dir web check`

Run: `pnpm --dir web build`

Expected: tests and checks pass; `web/build/index.html` exists.

- [ ] **Step 5: Commit**

```bash
git add web
git commit -m "feat: build exo-inspired topology dashboard"
```

### Task 7: Embed assets, release builds, docs, and end-to-end verification

**Files:**
- Modify: `internal/webui/embed.go`
- Create: `scripts/build-release.ps1`
- Create: `scripts/build-release.sh`
- Create: `README.md`

- [ ] **Step 1: Embed the production frontend with a safe fallback**

Use `//go:embed all:dist` from `internal/webui`. Build scripts replace `internal/webui/dist` with `web/build`; the repository keeps the placeholder so `go test ./...` works before a frontend build.

- [ ] **Step 2: Implement release scripts**

Both scripts:

1. Install locked frontend dependencies.
2. Run frontend tests/check/build.
3. Copy `web/build` into `internal/webui/dist`.
4. Run `go test ./...`.
5. Cross-build Agent for `linux/amd64` and `linux/arm64`.
6. Build the center for the host platform.
7. Put outputs under `dist/`.

- [ ] **Step 3: Write README**

Document:

- Trusted isolated demo-network warning.
- Prerequisites.
- Build commands.
- Center startup and automatic address behavior.
- `--host`, `--port`, and `--demo-nodes`.
- One-line compute-node join.
- NVIDIA/AMD collection dependencies and graceful fallback.
- Uninstall commands for the Agent systemd service.

- [ ] **Step 4: Run full verification**

Run: `go test ./...`

Run: `pnpm --dir web test`

Run: `pnpm --dir web check`

Run: `pnpm --dir web build`

Run:

```powershell
$env:GOOS='linux'; $env:GOARCH='amd64'; go build -o dist/demo-agent-linux-amd64 ./cmd/demo-agent
$env:GOARCH='arm64'; go build -o dist/demo-agent-linux-arm64 ./cmd/demo-agent
Remove-Item Env:GOOS; Remove-Item Env:GOARCH
go build -o dist/demo-server.exe ./cmd/demo-server
```

Expected: every command exits zero and all three binaries exist.

- [ ] **Step 5: Browser smoke test**

Start: `dist/demo-server.exe --demo-nodes 5`

Verify:

- Header reports the server-selected URL.
- Five simulated nodes appear around the center.
- NVIDIA and AMD nodes both show GPU details.
- Selecting a node opens its drawer.
- Add Node shows the current origin in the curl command.
- Connection indicator changes if the server stops.

- [ ] **Step 6: Commit**

```bash
git add internal/webui scripts README.md
git commit -m "build: package and document topology demo"
```

### Task 8: Final quality gate

**Files:**
- Modify only files implicated by verification failures.

- [ ] **Step 1: Run formatters**

Run: `gofmt -w cmd internal`

Run: `pnpm --dir web exec prettier --write "src/**/*.{ts,svelte,css}"`

- [ ] **Step 2: Run all automated checks again**

Run: `go test ./...`

Run: `go vet ./...`

Run: `pnpm --dir web test`

Run: `pnpm --dir web check`

Run: `pnpm --dir web build`

Expected: all commands exit zero.

- [ ] **Step 3: Check repository state and inspect the final diff**

Run: `git status --short`

Run: `git diff --check`

Expected: no whitespace errors and only intended files are modified.

- [ ] **Step 4: Commit any verification fixes**

```bash
git add .
git commit -m "chore: complete topology demo verification"
```
