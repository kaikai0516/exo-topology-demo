# Exo Topology Demo Design

## 1. Goal

Build a small Linux cluster-topology demonstration inspired by exo's network model and visual language.

One central server automatically selects a LAN address and an available TCP port, serves the dashboard and agent installer, and receives compute-node heartbeats. A compute server joins with one curl command and appears in the topology with its hardware configuration.

This is deliberately a demo. It does not include authentication, TLS, a database, WireGuard, remote shell access, high availability, or distributed inference.

## 2. Project Location and Technology

The project lives in `D:\project\exo-topology-demo`.

- Center: Go HTTP server using the standard library where practical.
- Agent: Go Linux binary.
- Dashboard: Svelte 5, TypeScript, and D3.
- Deployment targets: Ubuntu/Debian Linux on `amd64` and `arm64`.
- State: center-process memory only.

The center embeds the built dashboard and Linux agent binaries so that the deployed center can be distributed as one executable.

## 3. Runtime Architecture

```text
Browser
  | GET /api/topology
  | GET /api/events (SSE)
  v
Center server (auto-selected LAN IP and free port)
  ^
  | POST /api/heartbeat every 5 seconds
  |
Compute agent installed by:
curl -fsSL http://10.0.0.8:43127/join.sh | sudo bash
```

The center appears as the fixed middle node. Compute nodes form a radial star around it. This is a visualization of center-to-agent communication, not a claim that compute nodes have direct links to one another.

## 4. Center Startup and Address Selection

When no explicit address is supplied, the center:

1. Opens a UDP socket toward a public routing address without sending application data.
2. Uses the socket's selected local address as the preferred LAN address.
3. Falls back to the first active, non-loopback private IPv4 address.
4. Listens on `0.0.0.0:0`, allowing the operating system to allocate a free TCP port.
5. Prints the selected dashboard URL and complete join command.

Example:

```text
Dashboard: http://10.0.0.8:43127
Join: curl -fsSL http://10.0.0.8:43127/join.sh | sudo bash
```

Command-line overrides allow an operator to specify the advertised host and listen port when automatic selection is unsuitable.

## 5. Agent Installation and Lifecycle

`GET /join.sh` returns a Bash installer that:

1. Requires root.
2. Detects `amd64` or `arm64`.
3. Downloads the matching agent from the center.
4. Installs it as `/usr/local/bin/exo-demo-agent`.
5. Writes `/etc/systemd/system/exo-demo-agent.service`.
6. Enables and starts the service.
7. Exits immediately with a readable error if any required step fails.

The center URL is embedded into the generated installer. No join token is used because this is a trusted-LAN demo.

The Agent derives a stable node ID from `/etc/machine-id`, with hostname as a fallback. It sends a heartbeat immediately and every five seconds thereafter. Failed posts use a bounded retry delay and do not terminate the service.

## 6. Hardware Inventory

Each heartbeat contains:

- Stable node ID
- Hostname
- Primary IP addresses
- OS name, version, kernel, and architecture
- CPU model, logical core count, and current aggregate utilization when available
- Total and used memory
- Total and used root-disk space
- GPU vendor, model, count, memory, utilization, and temperature when available
- Agent version and collection timestamp

GPU collection order:

1. NVIDIA metrics from `nvidia-smi`.
2. AMD metrics from `rocm-smi`.
3. GPU identity fallback from `lspci` for NVIDIA or AMD devices.

Missing commands or unsupported metrics never stop the heartbeat. Unavailable values are omitted in JSON and displayed as `N/A`.

## 7. Center State and Events

The center stores nodes in a mutex-protected in-memory map.

- A heartbeat creates or replaces the current node snapshot.
- A node is online when its last heartbeat is no older than 15 seconds.
- Offline nodes remain visible until the center restarts.
- The center itself is always represented as online.

HTTP endpoints:

- `GET /api/topology`: complete center and compute-node snapshot.
- `GET /api/events`: SSE stream that sends the latest complete topology after each change and periodic keepalives.
- `POST /api/heartbeat`: agent registration and metrics update.
- `GET /join.sh`: generated installer.
- `GET /downloads/agent-linux-amd64`: agent binary.
- `GET /downloads/agent-linux-arm64`: agent binary.
- `GET /healthz`: process health.

SSE uses complete snapshots rather than patches to keep the browser recovery path simple. On SSE reconnect, the dashboard fetches `/api/topology` before accepting new events.

## 8. Dashboard

The selected direction is the topology-first exo-inspired layout:

- Neutral black and dark-gray background.
- Yellow center node and accents.
- Green online nodes and gray offline nodes.
- Subtle grid, scanline, glow, and animated connection effects.
- Monospace command-center typography.

Layout:

1. Header: project name, connection state, online-node count, and `ADD NODE`.
2. Left rail: online nodes, CPU cores, total RAM, GPU count, and total GPU memory.
3. Main canvas: responsive D3/SVG radial topology centered on the server.
4. Node detail drawer: opens when a node is selected and shows all reported hardware information and last heartbeat.
5. Add-node modal: displays the generated curl command with a copy button.
6. Empty state: explains how to add the first compute node.

The UI supports desktop and narrow screens. On narrow screens the summary rail becomes a horizontal metric strip and the detail drawer becomes a bottom sheet.

## 9. Demo Mode

The center accepts a `--demo-nodes N` option. It creates deterministic simulated NVIDIA, AMD, CPU-only, online, and offline nodes without running external agents.

This mode is used for screenshots, frontend development, and single-machine demonstrations. Simulated nodes use the same API model as real agents.

## 10. Error Handling

- Hardware collectors return partial inventory instead of failing the entire heartbeat.
- The Agent logs HTTP failures and retries without executing commands received from the center.
- Invalid or oversized heartbeat bodies receive an HTTP error and are not stored.
- Slow SSE clients are disconnected rather than blocking heartbeat processing.
- Browser SSE failures update a visible connection indicator and trigger automatic reconnection.
- Installer download and systemd failures stop installation and print the failed step.

## 11. Testing and Verification

Go tests cover:

- LAN-address selection fallbacks
- Free-port listener behavior
- Heartbeat registration and replacement
- Online/offline boundary behavior
- SSE broadcast behavior
- NVIDIA `nvidia-smi` parsing
- AMD `rocm-smi` parsing
- `lspci` fallback parsing
- Installer generation

Frontend tests cover:

- API topology to D3 graph conversion
- Cluster summary aggregation
- Online/offline styling
- Missing GPU metrics

Verification includes:

- Go tests and static checks
- Svelte type checking and unit tests
- Production dashboard build
- Linux `amd64` and `arm64` Agent builds
- Center startup with simulated nodes
- Browser smoke test of topology, detail drawer, and join modal

## 12. Explicit Non-Goals

- Authentication, authorization, or encrypted transport
- Persistent node database
- Multi-center coordination
- Peer-to-peer compute-node discovery
- Real network bandwidth or latency measurement
- Workload scheduling
- Model deployment or inference
- Remote shell or arbitrary command execution
- Package repository or automatic upgrades

The README must state that the service is intended only for an isolated, trusted demo network.
