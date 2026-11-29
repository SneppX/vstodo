# Hacking

This document explains how to build, test, extend, and contribute to VSTodo.

## Prerequisites

- Go version declared in go.mod (currently Go 1.26.3).
- Node.js 18 or later for npm-wrapper and website tests.
- No third-party Go module dependencies. The Go implementation uses the standard library.

## Build

Build the CLI and installer:

```sh
go build -o vstodo .
go build -o vstodo-installer ./cmd/vstodo-installer
```

Build every Go package:

```sh
go build ./...
```

## Test and static checks

Run the complete Go test suite, vet, and build:

```sh
go test -count=1 ./...
go vet ./...
go build ./...
```

Run the race detector on platforms where the Go race runtime is supported:

```sh
go test -race -count=1 ./...
```

The repository contains unit and integration tests across the command, object, index, storage, packfile, transport, installer, and repository packages. Benchmarks are also available:

```sh
go test -bench=. ./...
```

The npm wrapper and static website use Node's built-in test runner; no test framework dependency is required:

```sh
cd npm
node --test install.test.js
node --test ../website/site.test.js
npm pack --dry-run --ignore-scripts
```

## Continuous integration

The GitHub Actions CI workflow currently validates:

- Go formatting, go vet, tests, and builds on Linux, Windows, and macOS.
- The Go race detector on Linux.
- Windows EXE/MSI installer builds and macOS PKG/DMG package builds.
- GoReleaser configuration and Linux package snapshot generation.
- npm installer validation and website source/deployment consistency on Linux, Windows, and macOS.

The Pages deployment workflow publishes the static site from docs/. The maintained website source is in website/; CI checks that the deployed copy stays synchronized.

## Repository layout

```
cmd/                  # standalone installer command
internal/             # repository engine and supporting packages
cmd_*.go              # CLI commands at the module root
c/                    # incomplete C implementation experiments; not release builds
docs/                 # documentation and GitHub Pages deployment
website/              # maintained website source
npm/                  # optional npm wrapper around release binaries
installer/            # native Windows installer definitions
benchmark/             # Go benchmarks
.github/workflows/     # CI, release, Pages and npm publishing automation
```

The Go implementation is the canonical production implementation. The C migration inventory is paused; C files are not built or tested as a supported VSTodo implementation.

## Code conventions

- Follow the conventions of the surrounding Go package.
- Keep the Go implementation standard-library-only unless a concrete, reviewed requirement justifies a dependency.
- Return errors instead of panicking in normal application paths.
- Wrap errors with context and %w where appropriate.
- Use path/filepath for filesystem paths.
- Add regression tests for bug fixes and tests for new behavior.
- Update documentation when command behavior, storage formats, compatibility, or security assumptions change.

## Release workflows

The release workflow builds binaries and native packages for an existing version tag. A separate workflow can create a version tag from a CI-verified release/vX.Y.Z branch that is already contained in main.

The npm publisher validates the matching GitHub Release, all required platform archives, the complete checksum manifest, installer tests, and package contents. The Release workflow dispatches npm publication only after every platform installer and checksum has been uploaded; the npm workflow can also be started manually with a release tag. This ordering prevents publication from racing ahead of release assets.

For npm trusted publishing, configure GitHub Actions trusted-publisher entries for organization `SneppX`, repository `vstodo`, and the workflows `release.yml` and `npm-publish.yml`; allow direct `npm publish`. Both workflows grant `id-token: write`. Then set the GitHub repository variable `NPM_TRUSTED_PUBLISHING=true`. npm requires the package to exist before trusted publishing can be configured, so the initial public package creation needs an npm granular access token with package publish permission (and bypass-2FA enabled if required) stored as the repository secret `NPM_TOKEN`. After the first successful publication, configure both OIDC publishers, set the variable, and revoke the bootstrap token. The workflow safely defers publication if neither authentication method is configured.

Release creation and npm publication are privileged distribution operations. Do not create a release tag, publish to npm, or upload release assets without explicit release authorization.

## Contributing

1. Fork the repository and create a focused feature branch.
2. Add implementation and regression tests.
3. Run the relevant checks above.
4. Update the command, architecture, security, or installation documentation when needed.
5. Open a pull request describing the change, test evidence, and compatibility impact.

## Further reading

- docs/ARCHITECTURE.md — system architecture and storage design
- docs/INTERNALS.md — object formats and storage details
- docs/COMMANDS.md — command reference
- docs/COMPARISON.md — current Git compatibility boundaries
- SECURITY.md — vulnerability reporting policy
- examples/ — embedded VSTodo examples
