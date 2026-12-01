# VSTodo Terminal Architecture

## Scope

VSTodo Terminal is the interactive terminal user interface (TUI) for VSTodo.
It runs inside an existing terminal emulator such as Windows Terminal,
PowerShell, CMD, Bash, Zsh, WezTerm or Ghostty.

It is not a terminal emulator. Building a terminal emulator, shell,
multiplexer or remote terminal server is outside the initial scope.

## Product goals

- Keyboard-first workflows with discoverable shortcuts.
- Fast operation on large repositories.
- Clear status, history, staging and conflict visualization.
- Reuse the VSTodo engine; never reimplement repository semantics in the UI.
- Preserve terminal accessibility, color capability detection and graceful
  operation over SSH.
- Work offline and without AI, plugins, telemetry or hosted services.

## Technology direction

The first implementation should remain in Go and evaluate Bubble Tea as the
TUI framework. Its model-update-view architecture fits an event-driven UI and
allows deterministic update tests. This is a framework selection, not yet a
dependency addition. Before adoption, prototype terminal resize handling,
Windows input behavior, cancellation, rendering performance and testability.

Keep terminal rendering behind a small adapter so the UI framework can be
replaced without changing repository services.

## Layered architecture

1. **Presentation** — screens, reusable components, themes, keymaps and command
   palette.
2. **Application actions** — typed user intents such as stage hunk, create
   commit, switch branch, resolve conflict and restore snapshot.
3. **VSTodo service boundary** — application-level operations that validate
   requests, enforce safety and coordinate transactions.
4. **Core engine** — existing repository, object, index, ref, storage and
   transport packages.

The TUI must not directly mutate VSTodo metadata files, construct Git objects,
or shell out to Git to perform VSTodo operations. It may invoke external tools
only through an explicit, user-visible integration boundary.

## Initial screens

| Screen | Responsibilities |
|---|---|
| Repository dashboard | Current branch, status summary, remotes and health |
| File changes | Untracked/modified/staged files and file selection |
| Diff viewer | Unified and side-by-side diff, hunk navigation |
| Commit composer | Message editing, identity display and commit preview |
| History graph | Commit ancestry, branches, tags and commit details |
| Branch manager | Create, rename, switch and inspect branches |
| Conflict studio | Base/ours/theirs view and explicit resolution |
| Remote manager | Remotes, fetch/push status and transfer progress |
| Recovery center | Stash, snapshots, operation journal and recovery actions |
| Settings | Keymaps, theme, color mode and confirmation preferences |

Do not expose actions that the engine cannot safely perform. Disable or explain
unsupported Git compatibility operations rather than silently approximating
them.

## Interaction model

- Global command palette with searchable actions.
- Consistent navigation, selection and context help.
- Explicit confirmation for destructive or history-rewriting actions.
- Preview before reset, clean, checkout-overwrite, rebase and recovery restore.
- Clear progress, cancellation and error messages for long operations.
- No hidden network requests; remote actions are explicit.
- No telemetry by default.

## Performance and reliability

- Use cancellable contexts for repository and remote operations.
- Keep expensive scans off the render/update path.
- Cache derived view models with repository generation identifiers; invalidate
  after mutations.
- Bound output buffers and diff sizes; provide paging for large files.
- Never load entire repository history merely to render the first screen.
- Preserve terminal state on normal exit and handle interruption safely.
- Test terminal resize, narrow dimensions, Unicode paths and Windows consoles.

## Testing strategy

- Unit-test reducers/update logic and command parsing.
- Use temporary repositories for service integration tests.
- Assert TUI actions produce the same state as equivalent CLI operations.
- Run scripted interaction tests for keyboard navigation and confirmations.
- Test Linux, Windows and macOS terminal behavior.
- Benchmark startup, status refresh, history paging and large diffs.
- Keep visual snapshots deterministic and independent of terminal color theme.

## Initial delivery milestones

1. Read-only repository dashboard and status.
2. File list and diff viewer.
3. Safe staging and commit composer.
4. History graph and branch manager.
5. Conflict studio and interactive rebase support after engine parity.
6. Recovery center and workspace features after journal/snapshot primitives.

The first release should be a reliable TUI for existing VSTodo operations, not a
parallel version-control engine or a terminal emulator.
