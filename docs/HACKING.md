# Hacking

This document explains how to build, test, extend, and contribute to VSTodo.

## Prerequisites

- The Go toolchain version declared in `go.mod` (currently Go 1.26.11).
- Node.js 24 or later for the static website tests.
- A C compiler is not required: the files under `c/` are incomplete migration experiments and are not part of the supported build.

## Build

Build the CLI and native installer helper:

```sh
go build -o vstodo .
go build -o vstodo-installer ./cmd/vstodo-installer
go build ./...
```

## Test and static checks

Run the complete test suite, static analysis, and build:

```sh
go test -count=1 ./...
go vet ./...
go build ./...
```

Run the race detector on supported platforms:

```sh
go test -race -count=1 ./...
```

Run benchmarks:

```sh
go test -bench=. ./...
```

Validate the maintained static website:

```sh
node --test website/site.test.js
```

## Continuous integration

The GitHub Actions workflows validate:

- Go formatting, vet, tests, and builds on Linux, Windows, and macOS.
- The Go race detector on Linux.
- Windows x64/ARM64 EXE and MSI installer builds.
- macOS PKG and DMG installer builds.
- Go module tidiness, dependency checksums, and reachable-code vulnerability scanning.
- The Sigstore provenance verifier against a known-good fixture and tampered data.
- Website source and native-download documentation.
- GoReleaser configuration and Linux package snapshot generation.

The Pages workflow deploys the documentation site. The maintained website source lives in `website/`; the site test checks its release-download content.

## Repository layout

Current production paths:

```
cmd/                   # standalone installer helper
cmd_*.go               # CLI commands at the module root
internal/              # production repository engine and supporting packages
c/                     # incomplete C experiments; not a supported build
docs/                  # architecture, command, and engineering documentation
website/               # maintained static website source
installer/             # native Windows installer definitions
benchmark/             # Go benchmarks
.github/workflows/      # CI, native release, and Pages workflows
```

Planned monorepo boundaries (introduced only when implementation exists):

```
terminal/              # interactive TUI connected to the Go engine
compat/git/            # Git compatibility adapters and fixtures
tests/interoperability/ # differential tests against real Git
sdk/                   # stable public APIs and language bindings
desktop/               # graphical client
```

Do not create empty placeholder directories. Keep the current root CLI and
internal package paths stable while adding new components. See Architecture,
Roadmap, Git compatibility matrix, and Terminal architecture.

The Go implementation is the canonical production implementation. The C migration inventory is incomplete, is not built by CI, and must not be treated as a supported or production-ready implementation.

## Code conventions

- Follow the conventions of the surrounding Go package.
- Keep dependencies limited to concrete, reviewed requirements. The Sigstore Go library is currently required by release-provenance verification; its complete dependency graph is recorded in `go.mod` and `go.sum`.
- Return errors instead of panicking in normal application paths.
- Wrap errors with context and `%w` where appropriate.
- Use `path/filepath` for filesystem paths.
- Add regression tests for bug fixes and tests for new behavior.
- Update command, architecture, security, and installation documentation when behavior or compatibility changes.

## Release workflows

The release workflow builds native binaries and platform packages from an existing version tag. Release assets are intended to be distributed as verified native downloads, with checksums and provenance verification.

Release creation, tag creation, and upload of public release assets are privileged distribution operations. Do not create a release tag, publish a release, or upload release assets without explicit release authorization. CI snapshot builds validate packaging but do not publish a release.

## Contributing

1. Create a focused branch from the current `main`.
2. Make a narrowly scoped change and add regression tests.
3. Run the relevant checks above.
4. Update documentation when command behavior, storage formats, or security assumptions change.
5. Submit changes through the repository's authorized contribution workflow. For maintainer-owned changes, preserve history and require relevant CI checks to pass before updating `main`.

## Further reading

- `docs/ARCHITECTURE.md` — system architecture and storage design
- `docs/INTERNALS.md` — object formats and storage details
- `docs/COMMANDS.md` — command reference
- `docs/COMPARISON.md` — current Git compatibility summary
- `docs/COMPATIBILITY-MATRIX.md` — feature-by-feature compatibility status
- `docs/ROADMAP.md` — phased product and engineering roadmap
- `docs/TERMINAL-ARCHITECTURE.md` — planned interactive terminal architecture
- `SECURITY.md` — vulnerability reporting policy
- `examples/` — embedded VSTodo examples
