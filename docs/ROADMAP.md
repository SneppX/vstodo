# VSTodo Product and Engineering Roadmap

## Product direction

VSTodo is a product ecosystem within the SneppX organization. The existing
SneppX/vstodo repository is the canonical monorepo while the core engine, CLI,
interactive terminal, desktop client, SDK, tests, website and documentation
share code and release processes.

Do not create a separate VSTodo organization. Do not create separate service
repositories until a product has a stable interface and a real independent
deployment, security, scaling or release requirement.

## Non-negotiable principles

- Preserve Git interoperability where claimed; test against real Git.
- Keep VSTodo-native capabilities separate from Git-compatible formats.
- Keep Go as the canonical production implementation until another
  implementation proves complete behavioral and format parity.
- Keep the C directory experimental; do not resume a Go-to-C rewrite without a
  measured requirement and an explicit parity plan.
- Preserve user repositories and Git metadata during adoption, migration and
  recovery.
- Make telemetry opt-in, plugins permission-controlled, and AI optional.
- Prefer free/open-source dependencies and avoid premature services.
- Require relevant CI checks to pass before updating main.
- Do not create public tags or releases without explicit release authorization.

## Phase 0 — Repository foundation

- [x] Confirm vstodo as the canonical monorepo.
- [x] Keep server, review, actions and agent as future separate repositories.
- [x] Normalize the malformed .gitignore encoding and remove its stray binary
      suffix.
- [x] Set the current source license to Apache License 2.0 after confirming
      the available repository history is authored by the same maintainer.
- [x] Maintain this architecture, roadmap and compatibility matrix.
- [ ] Inventory old branches and classify each as merged, active, or stale
      before deleting anything.

Previously distributed copies and releases retain the license rights granted
under the license that accompanied those distributions.

**Exit gate:** clean repository metadata, accurate documentation, confirmed
license ownership, and a reviewed compatibility matrix.

## Phase 1 — Core correctness and safety

- [ ] Introduce an algorithm-neutral object ID and hash interface while
      preserving SHA-1 repository compatibility.
- [ ] Design SHA-256 repository support end to end before implementing it:
      object IDs, refs, indexes, pack indexes, transport and migration.
- [ ] Complete index parsing and writing, including conflict stages and
      supported extensions.
- [ ] Implement Git-compatible symlink mode 120000 with safe checkout.
- [ ] Add packed refs, reflogs and multi-ref transaction semantics.
- [ ] Audit tree ordering, duplicate names, modes and malformed payloads.
- [ ] Harden path handling, symlink races, atomic writes and crash recovery.
- [ ] Add differential tests for every changed format and operation.

**Exit gate:** no data-loss regressions, cross-platform tests pass, and every
newly supported format is accepted by Git.

## Phase 2 — Storage scalability and repository maintenance

- [ ] Replace whole-pack decoding with bounded-memory indexed/random-access
      object lookup.
- [ ] Implement safe repacking and pack expiration.
- [ ] Add multi-pack index and bitmap support where justified.
- [ ] Add alternates and object database maintenance semantics.
- [ ] Implement fsck coverage across loose and packed objects.
- [ ] Benchmark large repositories and establish memory/latency budgets.

**Exit gate:** large-repository benchmarks, fuzzing and crash-recovery tests
pass without unbounded memory growth.

## Phase 3 — Git transport and workflows

- [ ] Implement Git protocol v2 negotiation.
- [ ] Add SSH transport with host-key verification and safe credential handling.
- [ ] Expand fetch/push to multi-ref, tags, atomic updates and refspecs.
- [ ] Add shallow and partial clone only with a correct promisor-object model.
- [ ] Implement submodule and Git LFS interoperability in separately testable
      layers.
- [ ] Improve revision parsing, diff, rename detection, merge and rebase
      semantics.
- [ ] Complete linked worktree behavior.

**Exit gate:** interoperability against real Git clients and servers, including
auth, redirects, conflicts and interrupted transfers.

## Phase 4 — VSTodo Terminal

- [ ] Build a keyboard-first TUI connected to the VSTodo application services.
- [ ] Add repository dashboard, status, file browser and hunk staging.
- [ ] Add commit history graph, branch/tag manager and diff viewer.
- [ ] Add merge conflict studio and interactive rebase editor.
- [ ] Add stash, recovery, snapshots and operation timeline.
- [ ] Add command palette, help, keymap customization and accessible navigation.
- [ ] Add multiple repository sessions only after single-repository workflows
      are stable.

**Exit gate:** TUI actions produce the same repository state as the CLI and
pass integration tests without shelling out to Git.

## Phase 5 — Native VSTodo capabilities

- [ ] Operation journal with inspectable, reversible operations.
- [ ] Snapshots and crash-safe recovery.
- [ ] Parallel workspaces and isolated branch environments.
- [ ] Native large-file storage with chunking, deduplication and integrity
      checks, while retaining Git LFS interoperability as a separate feature.
- [ ] Sandboxed automation with explicit permissions.
- [ ] Optional plugin API with versioning and capability boundaries.

**Exit gate:** documented repository format versioning, migration tools, backup
and restore tests, and security review.

## Phase 6 — Desktop and developer ecosystem

- [ ] Build VSTodo Studio using shared engine services.
- [ ] Publish a stable SDK only after API and repository-format stability.
- [ ] Add IDE integrations and language bindings.
- [ ] Create vstodo-server when hosting and authentication need independent
      operations.
- [ ] Create vstodo-review for review workflows and merge governance.
- [ ] Create vstodo-actions for isolated CI/build automation.
- [ ] Create vstodo-agent as an optional integration, never a core runtime
      dependency.

**Exit gate:** explicit service APIs, threat models, operational budgets,
independent release plans and tested upgrade paths.

## Phase 7 — Production readiness

- [ ] Full compatibility and regression corpus.
- [ ] Parser fuzzing, security review and dependency audit.
- [ ] Linux, Windows and macOS release validation.
- [ ] Reproducible build and provenance verification.
- [ ] Non-destructive Git adoption/export and upgrade drills.
- [ ] User documentation, recovery guidance and support policy.

**Exit gate:** release candidate passes compatibility, security, recovery,
performance and distribution checks. Public release still requires explicit
authorization.

## Repository strategy

Keep these components in SneppX/vstodo initially:

- Core engine and CLI
- Terminal TUI
- Shared compatibility tests and fixtures
- SDK and language bindings
- Desktop client
- Website and documentation
- Shared installer and release infrastructure

Create these separate repositories only when their independent boundaries
justify it:

- SneppX/vstodo-server
- SneppX/vstodo-review
- SneppX/vstodo-actions
- SneppX/vstodo-agent

This roadmap is intentionally gate-driven. A phase does not advance because
its directory exists; it advances when its correctness, security and
interoperability exit criteria are demonstrated.
