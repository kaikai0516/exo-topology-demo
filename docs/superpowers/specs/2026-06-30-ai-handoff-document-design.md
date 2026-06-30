# AI Handoff Document Design

## Goal

Add a root-level `AGENTS.md` that gives coding agents enough verified context to
work safely and efficiently in this repository without rediscovering the entire
project on every session.

The document is an operational handoff, not a replacement for `README.md`,
`docs/deployment-guide.md`, or `docs/frontend-design-spec.md`.

## Audience

The primary audience is an AI coding agent opening the repository with no prior
conversation context. Human contributors should also be able to use it as a
compact codebase map.

## Chosen Approach

Use one concise but complete `AGENTS.md` in the repository root. Keep it below
roughly 250 lines so automatic loading does not consume excessive context.

This is preferred over:

- a minimal command-only file, which forces every agent to rediscover the
  architecture and behavioral contracts;
- a link-only index, which does not provide enough context for safe changes.

## Required Sections

The document will contain:

1. Project purpose and demo-only security boundary.
2. Technology stack and runtime requirements.
3. End-to-end data flow from agent collection to browser updates.
4. Directory map and responsibilities of important files.
5. Backend, frontend, build, test, and deployment commands.
6. HTTP API and behavioral contracts, including heartbeat timing, SSE behavior,
   in-memory state, and simulated nodes.
7. Frontend visual and interaction constraints.
8. Git repository, branch, commit, and push guidance.
9. Change recipes mapping common tasks to source files and tests.
10. Known limitations and a short pre-change/post-change checklist.

## Source Of Truth

Statements in `AGENTS.md` must be derived from the current implementation and
configuration:

- Go behavior from `cmd/` and `internal/`;
- frontend behavior from `web/src/`;
- build commands from `scripts/build-release.*` and `web/package.json`;
- repository state from Git configuration and history;
- deployment details from `README.md` and `docs/deployment-guide.md`;
- visual constraints from `docs/frontend-design-spec.md`.

When a detail is likely to change, the document should point to the owning file
instead of duplicating a large implementation description.

## Git Guidance

The document will identify:

- remote repository: `git@github.com:kaikai0516/exo-topology-demo.git`;
- primary branch: `master`;
- current convention of short imperative Conventional Commit-style subjects;
- the expectation to inspect status and diff before committing;
- the expectation to run relevant tests before committing or pushing;
- that `.worktrees/`, `.tools/`, build outputs, dependencies, and executables
  are ignored and must not be committed.

Machine-specific credentials, private key paths, and the local SSH port-443
override must not be documented in the repository.

## Safety And Scope

The handoff must make these constraints prominent:

- this is a demo for isolated, trusted networks;
- there is no authentication, authorization, TLS, or persistence;
- the server must not be presented as production-ready;
- API/model changes require synchronized Go and TypeScript updates;
- generated frontend assets under `internal/webui/dist/` are embedded and must
  be rebuilt when frontend behavior changes;
- unrelated refactors should not be mixed into focused changes.

## Verification

Before delivery:

1. Check the file for placeholders and stale assumptions.
2. Confirm all referenced paths exist.
3. Confirm commands match package scripts and release scripts.
4. Confirm Git remote and primary branch.
5. Run the repository's Go and frontend test/check suites.
6. Review the final diff, commit it, push it, and verify the remote commit.

## Success Criteria

An unfamiliar agent reading only `AGENTS.md` should be able to:

- explain the system architecture and data flow;
- identify the correct files for a backend, agent, API, or UI change;
- run focused tests and the full release verification;
- preserve the project's visual and behavioral contracts;
- use Git without committing generated local clutter or exposing credentials;
- recognize the project's production limitations before suggesting deployment.
