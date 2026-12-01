# Git Compatibility Matrix

This document is the authoritative feature-level statement of VSTodo's Git
interoperability. It distinguishes implemented subsets from complete
compatibility. A command name or successful happy-path test is not proof of
full Git behavior.

Status meanings:

- **Supported subset** — implemented behavior has focused tests; documented
  limitations remain.
- **Partial** — basic paths exist, but important semantics or edge cases are
  missing.
- **Not implemented** — no supported implementation is claimed.
- **Needs audit** — implementation exists but compatibility has not yet been
  established against a sufficiently broad Git fixture corpus.

## Repository formats and storage

| Area | Status | Current boundary | Acceptance gate |
|---|---|---|---|
| SHA-1 object IDs | Supported subset | Git object header hashing and 20-byte IDs | Differential object IDs for all object types and boundary sizes |
| SHA-256 object format | Not implemented | No 32-byte object-ID repository format | Clone, read, write, fetch and push SHA-256 repositories against Git |
| Loose objects | Supported subset | Blob/tree/commit/tag serialization and zlib storage | Git fsck and byte-level fixture corpus |
| Tree serialization | Supported subset | Canonical directory mode 40000, Git base-name ordering; legacy 040000 remains readable | Git-generated tree fixtures, directory/file prefix collisions, malformed mode/name cases |
| Packfiles | Partial | Pack and index v2; supported delta forms; full-pack decode | Random-access bounded-memory reads, malformed-input fuzzing, Git-generated corpus |
| Multi-pack index and bitmaps | Not implemented | No MIDX or bitmap maintenance | Read/write interoperability and Git maintenance round trips |
| Alternates | Not implemented | No object database alternates | Shared object lookup and safe lifecycle tests |
| Cruft packs and repacking | Not implemented | GC prunes unreachable loose objects only | Repack, prune, expiry and crash-recovery tests |

## Index and working tree

| Area | Status | Current boundary | Acceptance gate |
|---|---|---|---|
| Index v2 | Supported subset | DIRC v2, checksum, supported file modes, path validation, duplicate rejection, stage/extended-flag checks, padding and extension framing | Git-generated and VSTodo-generated index round trips; long-path and malformed-entry corpus |
| Index v3/v4 | Not implemented | No v3/v4 path compression support | Differential index fixtures and Git acceptance |
| Conflict stages | Not implemented | Non-stage-zero entries rejected | Stage 1/2/3 lifecycle and merge-resolution parity |
| Split/sparse index | Not implemented | No split or sparse index semantics | Git sparse-checkout and split-index interoperability |
| Symlinks | Not implemented | Symlink paths rejected for staging | Mode 120000 add, checkout, status, diff and round-trip tests |
| Executable bits | Partial | Regular/executable modes are represented | Cross-platform mode behavior and checkout tests |
| Case/Unicode paths | Needs audit | Platform-specific behavior not certified | Windows/macOS/Linux corpus and normalization/security tests |
| Attributes and filters | Not implemented | No complete .gitattributes clean/smudge behavior | Filter ordering, path matching and failure semantics |

## References and history

| Area | Status | Current boundary | Acceptance gate |
|---|---|---|---|
| Loose refs and symbolic HEAD | Supported subset | Plain refs and symbolic resolution | Git ref fixture corpus |
| Packed refs | Partial | Read-only packed-refs parsing, peeled-tag metadata validation, loose-ref precedence; no packed-refs rewrite/prune | Git pack-refs read fixtures, loose overrides, deletion and repack lifecycle |
| Reflogs | Not implemented | No reflog records or expiry | Reflog creation, recovery and expiry parity |
| Ref transactions | Partial | Individual lock/CAS updates | Atomic multi-ref transaction tests |
| Reftable | Not implemented | No reftable backend | Git reftable fixtures and migration tests |
| Revision expressions | Needs audit | Basic command-specific revision handling | Git rev-parse differential corpus |
| Diff and rename detection | Partial | Basic diff paths; advanced algorithms incomplete | Rename/copy, binary, whitespace and algorithm corpus |
| Merge/rebase | Partial | Basic merge and rebase commands | Conflict stages, rename conflicts, strategies and recovery |
| Worktrees | Partial | Initial VSTodo worktree support | Linked admin metadata, locks, branch occupancy and prune parity |
| Submodules | Not implemented | No .gitmodules lifecycle | Nested, recursive, detached and update scenarios |

## Remote transport

| Area | Status | Current boundary | Acceptance gate |
|---|---|---|---|
| Local repository operations | Supported subset | Native VSTodo repository operations | Git adoption/export fixture corpus |
| HTTP/HTTPS smart transport | Partial | Discovery, clone, fetch, pull and conservative single-branch push | Real Git server matrix, auth, redirects and protocol error tests |
| SSH transport | Not implemented | No SSH remote helper | OpenSSH interoperability and host-key policy tests |
| Git protocol v2 | Not implemented | Initial smart-HTTP protocol only | v2 capability negotiation and command tests |
| Shallow clone/fetch | Not implemented | No shallow boundaries | Depth/deepen/unshallow parity |
| Partial clone/promisor objects | Not implemented | No promisor model | Filter negotiation and lazy object retrieval |
| Multi-ref/tag/force push | Not implemented | Single-branch fast-forward-only push | Atomic, non-fast-forward, tag and deletion tests |
| Credential helpers | Not implemented | Environment-token authentication for GitHub | Helper protocol, secret redaction and platform tests |

## Security, maintenance and migration

| Area | Status | Current boundary | Acceptance gate |
|---|---|---|---|
| Path traversal defense | Partial | Existing path and pack safety controls | Property tests, symlink races and cross-platform adversarial fixtures |
| Object/pack validation | Partial | Bounds and checksum validation exist | Fuzzing, malformed corpus and resource-exhaustion tests |
| Hooks and sandboxing | Not implemented | No hook execution contract | Explicit trust policy and sandbox design before implementation |
| Git LFS | Not implemented | No pointer or batch API interoperability | LFS pointer, transfer and migration tests |
| Signing | Partial | Release provenance verification; commit/tag signing not established | Signed commit/tag creation and verification interoperability |
| Git adoption | Partial | Imports supported objects/refs/config while preserving .git | Non-destructive fixtures for unusual layouts and interrupted migration |
| Repository fsck | Partial | VSTodo integrity checks | Git fsck cross-validation and corrupt object corpus |
| Recovery and GC | Partial | Loose unreachable-object pruning; no pack repacking | Recovery drills, pack maintenance and crash consistency |

## Compatibility test policy

1. Keep a pinned, documented Git version for reproducible CI, and periodically
   test the latest stable Git release.
2. Generate fixtures with Git as well as VSTodo; do not test only self-produced
   repositories.
3. Compare object IDs, serialized bytes, index entries, refs, command output
   where stable, and final repository state.
4. Run destructive and malformed-input cases only in disposable repositories.
5. Test Linux, Windows, and macOS, including filesystem-specific semantics.
6. Fuzz parsers for objects, indexes, packs, refs, pathspecs and transport
   responses. Enforce resource limits in every untrusted-input path.
7. Do not mark a row Supported until its acceptance gate passes and the
   documented edge cases are covered.

The matrix is a living engineering contract, not a claim of drop-in Git
replacement. Update it in the same change that adds or changes compatibility.
