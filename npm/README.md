# VSTodo npm wrapper

The vstodo npm package is a small distribution wrapper for the native VSTodo Go CLI. It is not a JavaScript implementation of the version-control engine.

## Installation

After the first public npm publication, install VSTodo globally with:

```sh
npm install -g vstodo
vstodo --help
```

**Publication status:** the npm wrapper is implemented and tested, but the unscoped `vstodo` package has not yet been published. The command above will become available after the initial npm publication succeeds.

The package supports Linux, macOS, and Windows on x64 and ARM64 Node.js platforms. The installer selects the matching archive from the corresponding VSTodo GitHub Release. The release pipeline now builds native Windows EXE and MSI installers for x64 and ARM64; those assets will appear starting with the next release. Older releases may provide only the portable ARM64 ZIP.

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

Publishing is handled by `.github/workflows/npm-publish.yml`. It validates the release tag, package version, required platform archives, checksum manifest, npm tests, and package contents before publishing. It does not run the package's postinstall script while publishing. The workflow runs for pushes to `main`, published GitHub Releases, and manual dispatch; it skips an already-published version and defers publication when its matching GitHub Release is not ready.

**Preferred authentication: npm trusted publishing (OIDC)**

After the initial package exists on npm, open its settings and add a GitHub Actions trusted publisher with organization `SneppX`, repository `vstodo`, and workflow filename `npm-publish.yml`. Allow direct `npm publish`. Then set the GitHub repository variable `NPM_TRUSTED_PUBLISHING` to `true`. The workflow uses Node.js 22 and npm 11.5.1 or later and publishes with provenance from this public GitHub repository.

**Initial publication / fallback**

For the initial publication, add an npm granular access token with package publish permission as the GitHub repository secret `NPM_TOKEN`. After the package is created, configure OIDC trusted publishing, set `NPM_TRUSTED_PUBLISHING=true`, and remove the long-lived token. If neither authentication method is configured, the workflow validates the package and release but safely defers publication instead of failing.

The workflow checks for publication after a push to `main` or a published GitHub Release, and it can also be started manually with a release tag. It skips versions already present on npm and waits for the matching GitHub Release assets before publishing.
