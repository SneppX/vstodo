# Architecture

`vstodo` is an independently implemented version-control system written in Go. It does not copy or reverse-engineer Git's source code. It uses Git-compatible object serialization and a subset of Git smart-HTTP for interoperability. The core is implemented in Go with a deliberately small runtime surface. Release provenance verification uses the Sigstore Go library; the complete dependency graph is pinned in `go.mod` and `go.sum`. The library lives under `internal/` and the command-line interface lives in package `main` at the repository root.

## Design goals

- **Compatibility first**: preserve Git's documented on-disk and wire formats where interoperability is a goal, and verify behavior against real Git.
- **Separate native features**: VSTodo-exclusive workflows must not silently alter Git-compatible object, index, ref, or transport semantics.

- **Content-addressed storage**: every object is named by the SHA-1 of its
  content, exactly as Git does. This gives deduplication, integrity, and
  immutability for free.
- **Git-compatible object model**: blobs, trees, commits, and annotated tags use
  the same header format and serialization as Git, so `vstodo` objects can be
  read by Git tooling (and vice versa) for the core object types.
- **Git-compatible index**: the staging area reads and writes Git index v2 files, preserving file modes and validating checksums. Legacy VSTodo text indexes are still accepted for migration.
- **Pluggable storage**: the object store is an interface (`object.Store`) with
  a loose-files implementation (`storage.LooseStore`). The storage package also
  provides a durable indexed-pack backend (`storage.PackStore`) for validated
  pack publication and object lookup.
- **HTTP remote interoperability**: the transport layer supports smart-HTTP
  reference discovery, clone, fetch, pull, and fast-forward-only branch push.
- **Embeddable library**: the `app.App` type wires together repo, store, index,
  and refs so Go programs can use `vstodo` as an embedded VCS.

## Module layout

```
vstodo/                      # module root, package main (CLI)
├── main.go                  # CLI entry point and command dispatch
├── util.go                  # shared helpers used by commands
├── cmd_*.go                 # one file per command (init, add, commit, ...)
├── go.mod                   # module metadata and pinned Sigstore dependency graph
├── README.md
├── docs/                    # project documentation
├── examples/                # standalone embedded-VCS example programs
├── benchmark/               # Go benchmarks (go test -bench=.)
└── internal/                # library packages
    ├── app/                 # wires Repo, Store, Index, Refs into an App
    ├── commit/              # commit object build/parse
    ├── index/               # staging area (path -> blob digest)
    ├── object/              # object model, hashing, marshaling, zlib
    ├── packfile/            # packfile reader/writer and delta resolution
    ├── ref/                 # HEAD, branches, tags, remote-tracking refs
    ├── repo/                # repository discovery/init and path helpers
    ├── sha1/                # SHA-1 digest type and hashing helpers
    ├── storage/             # loose and durable indexed-pack storage
    ├── transport/           # HTTP smart-transport discovery/fetch/push
    ├── tree/                # tree object build/parse
    └── walk/                # commit-graph traversal
```

## Object model

`vstodo` has four object types, mirroring Git:

| Type | Purpose | Contains |
|------|---------|----------|
| `blob` | File content | raw file bytes |
| `tree` | Directory | list of `(mode, name, sha1)` entries |
| `commit` | Snapshot | pointer to a root tree, zero or more parent commits, author/committer, message |
| `tag` | Annotated reference | target object, target type, tagger, message |

All objects share the same on-disk envelope:

```
<type> <size in bytes>\0<content>
```

For example a blob holding `"hello\n"` is addressed by:

```
SHA1("blob 6\0hello\n")
```

where the header is ASCII and `\0` is a single NUL byte. The full object is
zlib-compressed and stored at `.vstodo/objects/<first 2 hex>/<remaining 38 hex>`
when stored as a loose object.

## Storage layout

```
.vstodo/                     # repository metadata (configurable via VSTODO_DIR)
├── HEAD
├── config
├── description
├── index
├── objects/
│   ├── <2-hex>/<38-hex>     # immutable zlib-compressed loose objects
│   └── pack/
│       ├── pack-<sha1>.pack # immutable Git-compatible pack
│       └── pack-<sha1>.idx  # Git pack index v2
└── refs/
    ├── heads/
    └── tags/
```

Loose objects are read-only after creation (mode `0444`). The store is
append-only: storing the same content twice yields the same path and is a no-op
from an addressing perspective.

`storage.PackStore` validates a complete pack before publishing it. It writes
the checksum-named pack first and its v2 index second; readers only discover
packs through index files, so an interrupted publication cannot expose an
unindexed pack. Both files are published through synced temporary files and
atomic hard links. Existing immutable files are accepted only if their bytes
match. New object writes continue to use loose storage.

The application uses `storage.PackStore` for object reads and writes.
Newly created objects remain loose. HTTP fetch validates the received pack,
publishes its immutable `.pack` and v2 `.idx` files, and only then advances
remote-tracking references. Local clone/fetch can enumerate and copy both loose
and packed objects. Parsed pack indexes are cached after successful validation;
the decoded-pack cache retains at most one pack and skips retaining packs above
its configured decoded-size budget.

Pack lookup is not yet random-access: the current reader decodes a complete pack
to resolve its objects and deltas. Delta dependencies are resolved through a
work queue rather than repeated full-pack scans. The reader enforces per-object
and aggregate decoded-data limits; the pack store also bounds on-disk pack and
index reads and rejects symlinked pack paths. Large packs therefore still
require substantial temporary memory and I/O despite these input limits.
Garbage collection can inspect reachability and prune unreachable loose objects,
but it does not repack, expire, or delete objects from immutable packfiles.
Pack maintenance and bounded-memory random access remain outstanding
compatibility and scalability work.

## Index

The index is `vstodo`'s staging area. It reads and writes Git index version 2
(`DIRC`) files, including the entry checksum, file modes, and optional
extension framing. Legacy VSTodo line-oriented indexes remain readable and are
converted to DIRC format on the next save. Index writes use an exclusive
sibling `.lock` file and atomic publication. Each loaded index retains its
original bytes; a save rejects a stale snapshot rather than overwriting another
process's newer staging state.

## Working-tree symlink policy

VSTodo does not yet encode symbolic links as Git tree entries with mode
`120000`. Until that object/index behavior is implemented:

- Worktree traversal records a symlink itself and never descends into a
  symlinked directory target.
- `add` rejects symlink paths and non-regular files instead of staging the
  target's contents.
- `status` reports a tracked regular-file path replaced by a symlink as
  modified; untracked symlinks remain untracked.
- Path resolution rejects existing symlinked parent components to prevent
  explicit paths from escaping the worktree.

This is a deliberate safety boundary, not full Git symlink interoperability.
Repositories that depend on symlink round-tripping should continue using Git
until VSTodo implements the symlink tree mode and corresponding checkout,
index, and transport semantics.

## Refs

Refs are plain text files under `.vstodo/refs/`:

- `HEAD` — either `ref: refs/heads/main` (symbolic) or a raw 40-hex digest
  (detached HEAD).
- `refs/heads/<name>` — branch tips (40-hex digest).
- `refs/tags/<name>` — annotated tags (40-hex digest).

Reading a ref follows symbolic pointers recursively.

## How it maps to Git

| Concept | `vstodo` | Git equivalent |
|---------|----------|----------------|
| Object store | `.vstodo/objects/<2>/<38>` and `.vstodo/objects/pack/*` | `.git/objects/*` |
| Object envelope | `<type> <size>\0<content>` | same |
| Compression | zlib (deflate) | zlib (deflate) |
| Hashing | SHA-1 | SHA-1 |
| Index | `.vstodo/index` (Git DIRC v2) | `.git/index` (binary) |
| HEAD | `.vstodo/HEAD` | `.git/HEAD` |
| Branches | `.vstodo/refs/heads/*` | `.git/refs/heads/*` |
| Tags | `.vstodo/refs/tags/*` | `.git/refs/tags/*` |
| Commit format | `tree`/`parent`/`author`/`committer`/blank/message | same |
| Tree entry | `<mode> <name>\0<20 bytes>` | same |

Because `vstodo` reuses Git's object formats byte-for-byte, its loose objects
and packfiles are compatible with Git's core object model. VSTodo currently
uses SHA-1 object IDs. It does not yet implement Git's complete configuration,
hooks, reflog, packed-refs, or every index extension and transport capability.
Compatibility is substantial but is not yet complete.

## Monorepo product boundaries

The vstodo repository is the canonical home for the VSTodo product family while
components share code and release processes. The existing Go engine and
root-level CLI remain the production foundation. New components are added
incrementally; this target layout is not a claim that every directory or
product already exists.

| Component | Responsibility | Initial location |
|-----------|----------------|------------------|
| Core engine | Repository, object, index, ref, pack and transport behavior | internal/ |
| CLI | Stable command-line interface | Repository root and cmd/ |
| Terminal | Interactive terminal UI (TUI), not a terminal emulator | terminal/ |
| Git compatibility | Compatibility adapters and differential fixtures | compat/git/ and tests/interoperability/ |
| SDK | Stable public APIs and language bindings | sdk/, only after API stabilization |
| Desktop | Graphical client sharing core services | desktop/, when implementation begins |
| Website and docs | Product site and engineering documentation | website/ and docs/ |

The first terminal implementation is planned as a Go TUI connected to VSTodo
services. Bubble Tea is the preferred framework candidate because it fits the
current Go implementation and has a simple model-update-view architecture.
It is not yet a runtime dependency. The TUI must call VSTodo application
services rather than shelling out to Git or duplicating repository logic.

Products that need independent deployment, permissions, scaling, or release
cycles may later move to separate repositories under the SneppX organization:
vstodo-server, vstodo-review, vstodo-actions, and vstodo-agent. Do not create
those repositories until their service boundaries and operational requirements
are real. Avoid premature microservices and duplicate core logic.

## Command families

Commands are split into three groups (see `vstodo help` and
`docs/COMMANDS.md`):

- **Core**: `init`, `add`, `commit`, `status`, `log`, `branch`, `checkout`,
  `diff`, `show`, `merge`, `tag`, `reset`, `rm`, `rebase`
- **Advanced**: `blame`, `bisect`, `stash`, `cherry-pick`, `notes`, `fsck`, `gc`,
  `worktree`, `bundle`
- **Plumbing**: `hash-object`, `cat-file`

The CLI entry point (`main.go`) routes the first argument to the matching
`cmd_*` function. Non-`init` commands require a repository to be present in the
current directory (or an ancestor).


## Adopted Git synchronization boundary

An adopted working tree contains two independent reference stores. VSTodo
does not assume that Git and VSTodo refs remain synchronized after adoption.

- \`git-status\` reads both branch tips and reports their names and commit IDs.
  It does not import objects or mutate repository state.
- \`sync-git\` imports and validates the Git object database, checks commit
  ancestry, then fast-forwards only the matching VSTodo branch.
- Before the final update, VSTodo acquires Git's standard branch lock, rechecks
  Git HEAD and the branch tip, and updates the VSTodo ref with compare-and-swap.
- Git refs, Git configuration, both indexes, and working files are preserved.
  The unchanged VSTodo index and working tree remain visible as changes against
  the newly advanced VSTodo HEAD.
- \`export-git\` remains the explicit reverse direction. Divergent histories
  require manual review; VSTodo never chooses a side or force-updates refs.

Synchronization operates on committed branch history only. It does not import
Git's staged or unstaged changes, merge arbitrary divergence, or provide
automatic two-way synchronization.
