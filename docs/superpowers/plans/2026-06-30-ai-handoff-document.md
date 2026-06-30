# AI Handoff Document Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create a verified root-level `AGENTS.md` that lets an unfamiliar AI agent understand, modify, test, and deliver this project safely.

**Architecture:** Keep one automatically discoverable operational guide in the repository root. Summarize stable contracts and point to owning source files for volatile details, while retaining the existing README, deployment guide, and frontend design specification as deeper references.

**Tech Stack:** Markdown, Git, Go 1.24, Svelte 5, TypeScript, D3, Vite, Vitest, pnpm

---

## File Structure

- Create: `AGENTS.md`
  - AI-facing project overview, architecture map, commands, contracts, Git workflow, limitations, and delivery checklist.
- Reference without modifying:
  - `README.md`
  - `docs/deployment-guide.md`
  - `docs/frontend-design-spec.md`
  - `cmd/`
  - `internal/`
  - `web/src/`
  - `scripts/build-release.ps1`
  - `scripts/build-release.sh`
  - `web/package.json`

### Task 1: Write The Root AI Handoff

**Files:**
- Create: `AGENTS.md`
- Reference: `docs/superpowers/specs/2026-06-30-ai-handoff-document-design.md`

- [ ] **Step 1: Create the document with the agreed sections**

Write `AGENTS.md` in concise Chinese with exact paths and literal commands. Use
the following section order:

```markdown
# AGENTS.md

## 项目定位
## 安全边界
## 技术栈与运行要求
## 系统架构与数据流
## 目录与关键文件
## 核心行为契约
## API
## 开发、测试与构建
## 前端约束
## 常见修改入口
## Git 协作
## 已知限制
## AI 接手检查清单
## 延伸文档
```

The content must explicitly state:

- the project is a trusted-network topology demo, not production software;
- the agent collects Linux/CPU/memory/disk/GPU inventory and posts every five
  seconds to `/api/heartbeat`;
- the in-memory store marks real nodes offline after 15 seconds;
- `/api/events` sends SSE snapshots and ten-second keepalives;
- the frontend fetches `/api/topology` before accepting SSE events and retries
  after one second;
- the web build is copied to `internal/webui/dist/` and embedded by Go;
- API/model changes must stay synchronized across Go and TypeScript;
- visual changes must follow `docs/frontend-design-spec.md`;
- the primary branch is `master` and the remote is
  `git@github.com:kaikai0516/exo-topology-demo.git`;
- machine-specific credentials, SSH keys, and local network overrides must
  never be committed.

- [ ] **Step 2: Add exact development and verification commands**

Include these command groups:

```powershell
go test ./...

Set-Location web
pnpm install --frozen-lockfile
pnpm test
pnpm check
pnpm build
Set-Location ..

./scripts/build-release.ps1
```

```bash
go test ./...
pnpm --dir web install --frozen-lockfile
pnpm --dir web test
pnpm --dir web check
pnpm --dir web build
./scripts/build-release.sh
```

Include focused-test guidance that maps Go changes to the nearest
`*_test.go` package and frontend data changes to:

```text
web/src/lib/api.test.ts
web/src/lib/topology.test.ts
```

- [ ] **Step 3: Add change recipes and the delivery checklist**

Map common tasks to their owners:

```text
Node/API schema        internal/model/model.go + web/src/lib/types.ts
Heartbeat/API/SSE      internal/server/server.go
Inventory collection  internal/agent/
Offline state/store    internal/cluster/store.go
Address selection      internal/network/address.go
Installer              internal/server/installer.go
Frontend stream        web/src/lib/api.ts
Topology transforms    web/src/lib/topology.ts
Topology rendering     web/src/lib/TopologyGraph.svelte
Page composition       web/src/routes/+page.svelte
Embedded frontend      internal/webui/
Release builds         scripts/build-release.*
```

End with a short checklist requiring an agent to inspect `git status`, read the
nearest tests before editing, run focused and full verification, review
`git diff --check` and `git diff`, avoid unrelated changes, and confirm the
remote commit after pushing.

### Task 2: Validate The Document Against The Repository

**Files:**
- Verify: `AGENTS.md`

- [ ] **Step 1: Check length, placeholders, paths, and whitespace**

Run:

```powershell
(Get-Content AGENTS.md).Count
rg -n "TBD|TODO|FIXME|<[^>]+>" AGENTS.md
git diff --check
```

Expected:

- line count is at most 250;
- placeholder search returns no matches;
- `git diff --check` exits successfully.

- [ ] **Step 2: Verify every documented path exists**

Run:

```powershell
@(
  'README.md',
  'docs/deployment-guide.md',
  'docs/frontend-design-spec.md',
  'cmd/demo-server/main.go',
  'cmd/demo-agent/main.go',
  'internal/model/model.go',
  'internal/server/server.go',
  'internal/cluster/store.go',
  'internal/network/address.go',
  'internal/agent',
  'internal/webui',
  'web/src/lib/api.ts',
  'web/src/lib/topology.ts',
  'web/src/lib/TopologyGraph.svelte',
  'web/src/routes/+page.svelte',
  'scripts/build-release.ps1',
  'scripts/build-release.sh'
) | ForEach-Object {
  if (-not (Test-Path $_)) { throw "Missing documented path: $_" }
}
```

Expected: exit code 0 with no missing-path exception.

- [ ] **Step 3: Run backend verification**

Run:

```powershell
go test ./...
```

Expected: every Go package passes.

- [ ] **Step 4: Run frontend verification**

Run:

```powershell
Set-Location web
pnpm test
pnpm check
pnpm build
Set-Location ..
```

Expected:

- Vitest reports all tests passed;
- `svelte-check` reports zero errors;
- Vite completes the production build.

- [ ] **Step 5: Review the final diff**

Run:

```powershell
git status --short
git diff -- AGENTS.md
```

Expected: `AGENTS.md` is the only implementation file added in this phase, and
its statements agree with the design specification and current source.

### Task 3: Commit, Push, And Verify

**Files:**
- Add: `AGENTS.md`
- Add: `docs/superpowers/plans/2026-06-30-ai-handoff-document.md`

- [ ] **Step 1: Commit the implementation plan**

Run:

```powershell
git add docs/superpowers/plans/2026-06-30-ai-handoff-document.md
git commit -m "docs: plan AI handoff guide"
```

Expected: one documentation commit containing only the plan.

- [ ] **Step 2: Commit the handoff document**

Run:

```powershell
git add AGENTS.md
git commit -m "docs: add AI project handoff"
```

Expected: one documentation commit containing `AGENTS.md`.

- [ ] **Step 3: Push master**

Run:

```powershell
git push origin master
```

Expected: Git reports `master -> master`.

- [ ] **Step 4: Verify local and remote commits match**

Run:

```powershell
$local = git rev-parse HEAD
$remoteLine = git ls-remote origin refs/heads/master
$remote = ($remoteLine -split '\s+')[0]
if ($local -ne $remote) { throw "Local and remote commits differ" }
git status --short --branch
```

Expected: hashes match and status reports `master...origin/master` with no
uncommitted files.
