# Comparison: VSTodo and Git

VSTodo is an independently implemented version-control system written in Go. It uses Git-compatible object serialization and a subset of Git smart-HTTP for interoperability. It is not a complete drop-in replacement for Git.

## Compatibility surface

- **Objects:** blobs, trees, commits, and tags use Git-compatible object headers, SHA-1 IDs, and payload encodings.
- **Index:** VSTodo reads and writes Git index v2 (DIRC) files, including checksums and file modes. Legacy VSTodo text indexes are still accepted and converted on save.
- **Packfiles:** VSTodo reads and writes Git packfiles and pack index v2 files, including supported delta forms.
- **Local storage:** new objects are written as loose objects. Received packs are validated and stored as immutable .pack and .idx files under .vstodo/objects/pack.
- **Remote protocol:** HTTP/HTTPS smart transport supports reference discovery, clone, fetch, pull, and a limited fast-forward-only branch push.
- **Not full Git compatibility:** VSTodo does not yet implement every Git command, transport, extension, object format, or repository metadata convention.

## Design comparison

| Area | Git | VSTodo today |
|------|-----|--------------|
| Implementation | Mature C and scripting codebase | Independent Go implementation; pinned Go module graph includes the Sigstore library used for release-provenance verification |
| Index | Binary, versioned, checksummed index | Git DIRC v2; legacy VSTodo text index migration |
| Local object storage | Loose objects, packfiles, alternates | Loose objects plus validated immutable pack/index files; no alternates |
| Object hashing | SHA-1 and SHA-256 repository formats | SHA-1 only |
| Refs | Loose and packed refs, transactions, reflogs | Loose refs, lockfiles and compare-and-swap updates; no reflogs or packed-refs |
| Branch operations | Extensive branch and worktree semantics | Branches, checkout, merge, rebase and basic worktree support |
| Remote discovery | Local, file, SSH and HTTP transports | HTTP/HTTPS smart-HTTP only |
| Fetch and clone | Full protocol and feature set | HTTP clone and fetch; incoming packs are validated and persisted |
| Pull | Fetch plus merge or rebase strategies | Fetch plus supported fast-forward or conservative merge paths |
| Push | Multiple refs, tags, force updates, options and hooks | One branch per push; fast-forward only; no tag or force push |
| Hooks | Extensive client and server hooks | Not implemented |
| Configuration | System, global, local, worktree and command scopes | Minimal repository-local configuration |
| Submodules | Supported | Not implemented |
| Garbage collection | Repack, prune, maintenance and expiration | Reachability-based pruning of loose objects; no pack repacking or pack expiration |

## Remote workflow currently supported

```sh
vstodo remote add origin https://github.com/owner/repository.git
vstodo ls-remote origin
vstodo clone https://github.com/owner/repository.git checkout
vstodo fetch origin
vstodo pull origin main
vstodo push origin main
```

For GitHub authentication, provide VSTODO_GITHUB_TOKEN or GITHUB_TOKEN through the environment. Remote URLs must not contain embedded credentials, query strings, or fragments. Authenticated remotes require HTTPS except for loopback development servers.

Push is intentionally conservative: it updates one branch, requires the advertised remote tip to be present locally and be an ancestor of the local tip, and checks the server's receive-pack status before updating the local remote-tracking ref. Individual local ref updates use compare-and-swap. A multi-ref fetch is not yet an all-or-nothing transaction; if a ref changes during the update phase, fetch reports the conflict and can be retried.

Force pushes, tag pushes, multi-ref pushes, SSH transport, partial clones, shallow clones, Git protocol v2, and full hook support are not implemented.

## Storage and repository trade-offs

The local object database uses loose objects for newly created data and immutable indexed packfiles for received packs. The packfile codec currently decodes a complete pack to resolve objects and deltas, so large packs can require substantial temporary memory and I/O. Pack lookup is not yet random-access.

Garbage collection can inspect reachability and prune unreachable loose objects. It does not repack, expire, or delete objects from immutable packfiles. The index uses Git DIRC v2 with checksum validation and stale-snapshot protection. Refs remain loose text files; individual updates use exclusive lockfiles and compare-and-swap, but multi-ref transactions, reflogs, and packed-refs are not implemented.

VSTodo does not yet support Git's SHA-256 repository format, submodules, object alternates, complete configuration scopes, or every linked-worktree behavior. Git repository adoption has its own documented layout limitations.

## Compatibility policy

Compatibility claims are feature-specific. A command existing in the CLI does
not imply complete Git semantics. The maintained compatibility matrix records
current support, limitations, and acceptance tests. A feature is considered
compatible only when its documented behavior passes differential tests against
an appropriate Git version on supported operating systems.

Do not migrate an important repository based only on this summary. Preserve
backups and validate the exact workflows, extensions, remotes, and repository
formats used by that project.

## Summary

VSTodo is an independent VCS with a compatible core object model, a Git-compatible index, persistent pack storage, and an initial HTTP smart-HTTP interoperability layer. Its local engine and supported transport are actively developed; compatibility should be checked against the actual workflow before migrating important repositories.
