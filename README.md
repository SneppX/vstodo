<p align="center">
  <img src="https://raw.githubusercontent.com/SneppX/Brandings/main/assets/logos/vstodo/raster/vstodo-horizontal-black-transparent.png#gh-light-mode-only" alt="VSTodo logo" width="260">
  <img src="https://raw.githubusercontent.com/SneppX/Brandings/main/assets/logos/vstodo/raster/vstodo-horizontal-white-transparent.png#gh-dark-mode-only" alt="VSTodo logo" width="260">
</p>

# VSTodo

**An independent version control system, built from the ground up in Go.**

VSTodo is an independent version control system with its own implementation of version-control fundamentals and Git-compatible interoperability.

- **Website:** https://sneppx.github.io/vstodo/
- **Downloads:** https://sneppx.github.io/vstodo/download.html
- **Documentation:** https://sneppx.github.io/vstodo/docs.html
- **Source and releases:** https://github.com/SneppX/vstodo

## Installation

Download an installer or portable archive from the [latest release](https://github.com/SneppX/vstodo/releases/latest). New releases include signed provenance; older releases may not.

| Platform | Available release formats |
| --- | --- |
| Windows x64 / ARM64 | EXE and MSI installers; ZIP archives (x64 and ARM64) |
| Linux x64 / ARM64 | DEB, RPM, APK, Arch package, TAR.GZ |
| macOS Intel / Apple Silicon | PKG installer, DMG, TAR.GZ |

See [Windows installation](windows-Install-README.md), [Linux installation](linux-Install-README.md) and [macOS installation](macOS-Install-README.md) for platform-specific instructions.

## Verify release downloads

New releases produced by the release workflow include a Sigstore-signed SLSA provenance bundle named `attestation.sigstore.json`. Verify the checksum manifest and each downloaded asset against the official VSTodo release workflow before installation:

```sh
gh attestation verify ./checksums.txt -R SneppX/vstodo --bundle ./attestation.sigstore.json --signer-workflow SneppX/vstodo/.github/workflows/release.yml
sha256sum --check --ignore-missing checksums.txt
gh attestation verify ./vstodo_<version>_linux_amd64.tar.gz -R SneppX/vstodo --bundle ./attestation.sigstore.json --signer-workflow SneppX/vstodo/.github/workflows/release.yml
```

On Windows PowerShell, verify the downloaded installer with the same bundle:

```powershell
gh attestation verify .\\vstodo-setup-<version>-windows-amd64.exe -R SneppX/vstodo --bundle .\\attestation.sigstore.json --signer-workflow SneppX/vstodo/.github/workflows/release.yml
Get-FileHash .\\vstodo-setup-<version>-windows-amd64.exe -Algorithm SHA256
```

The attestation bundle is a detached Sigstore object and is intentionally not listed in its own checksum manifest.

Use the exact asset filename you downloaded. GitHub CLI can also fetch the attestation online without the `--bundle` option. Older releases created before provenance was enabled may not have an attestation bundle.

These attestations verify the release workflow identity and build provenance. They are not Windows Authenticode signatures or Apple Developer ID signatures/notarization; those operating-system trust layers are separate and are not included yet.

## Core capabilities

- Repository initialization and Git repository adoption
- File staging, commits, status and history
- Branches, checkout, diff, show, merge and rebase
- Tags, reset, stash, cherry-pick, notes and blame
- Garbage collection, worktrees and repository bundles
- Git-compatible object formats and SHA-1 object hashing
- HTTP smart-transport reference discovery, clone, fetch, push and pull
- GitHub authentication using `VSTODO_GITHUB_TOKEN` or `GITHUB_TOKEN`
- A native VSTodo installer CLI for user-scoped install, upgrade, repair, verification and uninstall
- Global help, repository integrity checks, and Sigstore-verified release updates with SHA-256 asset validation

## Working-tree symlink support

VSTodo does not yet stage symbolic links as Git-compatible symlink entries. The
current safety policy is to list links without traversing their targets, reject
symlink paths during staging, and report a tracked path replaced by a symlink as
modified. Existing symlinked parent directories are rejected during path
resolution. Do not rely on symlink round-tripping until native symlink object
and index-mode support is implemented.

## Adopt an existing Git repository

Run `vstodo adopt` from an existing Git working tree to add VSTodo alongside Git. Adoption imports supported Git objects, refs and configuration while preserving the original Git repository. See the command documentation before adopting repositories with unusual layouts.

## Build from source

Requires the Go version declared in `go.mod`.

```sh
go test ./...
go build -o vstodo .
go build -o vstodo-installer ./cmd/vstodo-installer
```

## Use the VSTodo installer

The standalone installer manages a user-scoped installation, verifies installed file hashes, upgrades or repairs binaries, updates the user PATH, and uninstalls only files recorded in its manifest.

```sh
vstodo-installer install --source /path/to/vstodo
vstodo-installer verify
vstodo-installer upgrade --source /path/to/new/vstodo
vstodo-installer uninstall
```

The installer is included in native packages and portable release archives.

## Project status

VSTodo is under active development. Its CLI implements a broad set of local version-control operations and an initial HTTP remote transport. Git protocol coverage, security hardening, interoperability testing, and Windows/macOS platform signing remain active work.

## License

Apache License 2.0. See [LICENSE](LICENSE).
