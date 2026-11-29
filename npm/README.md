# VSTodo npm wrapper

The vstodo npm package is a small distribution wrapper for the native VSTodo Go CLI. It is not a JavaScript implementation of the version-control engine.

## Installation

After the package has been published to npm:

```sh
npm install --global vstodo
vstodo --help
```

The package supports Linux, macOS, and Windows on x64 and ARM64 Node.js platforms. The installer selects the matching archive from the corresponding VSTodo GitHub Release. Windows x64 and ARM64 also have native EXE and MSI installers for users who prefer system installation over the portable archive.

## Installation security

During postinstall, install.js:

1. Validates the requested release version and repository coordinate.
2. Downloads the release's checksums.txt manifest over HTTPS.
3. Downloads the matching platform archive from the official GitHub release.
4. Verifies the archive's SHA-256 digest before extraction.
5. Refuses untrusted or non-HTTPS redirects, enforces redirect and download-size limits, and applies a request timeout.
6. Confirms the expected VSTodo executable exists before completing installation.

The checksum manifest and archive are distributed by the same GitHub release. SHA-256 verification protects against corruption and mismatched assets; it does not replace signed release provenance. Native release packages are not currently code-signed or notarized.

## Development

Version 0.0.0 is reserved for development and skips the binary download. The wrapper tests use Node's built-in test runner:

```sh
node --test install.test.js
npm pack --dry-run --ignore-scripts
```

The package has no runtime npm dependencies. The install script uses Node.js built-ins and the platform's archive extraction utilities.

## Publishing

Publishing is a separate, manually triggered operation:

1. Build and publish the matching VSTodo GitHub Release first.
2. Set npm/package.json to the release version without the leading v.
3. Configure the repository's NPM_TOKEN secret.
4. Run the **Publish npm package** workflow with the matching release tag.

The workflow is defined in .github/workflows/npm-publish.yml. Do not publish a package until the corresponding release assets exist and the package version matches them.
