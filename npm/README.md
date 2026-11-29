# VSTodo npm wrapper

The vstodo npm package is a small distribution wrapper for the native VSTodo Go CLI. It is not a JavaScript implementation of the version-control engine.

## Installation

Install VSTodo globally from npm:

```sh
npm install -g vstodo
vstodo --help
```

The package supports Linux, macOS, and Windows on x64 and ARM64 Node.js platforms. The installer selects the matching archive from the corresponding VSTodo GitHub Release. The current `v0.2.0` release includes native Windows EXE/MSI installers for x64 and portable ZIP archives for x64 and ARM64. The release pipeline now also builds native ARM64 Windows EXE/MSI installers for subsequent releases.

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

Publishing is handled by `.github/workflows/npm-publish.yml`. It validates the release tag, package version, required platform archives, complete checksum manifest, npm tests, and package contents before publishing. It does not run the package's postinstall script while publishing. The `Release` workflow dispatches the npm publisher only after every platform installer and the complete checksum manifest have been uploaded. The npm workflow can also be started manually with a release tag. It skips an already-published version and safely defers when publisher authentication is missing.

**Preferred authentication: npm trusted publishing (OIDC)**

npm requires the package to exist before trusted publishing can be configured. After the first version is published, open the package settings and add two GitHub Actions trusted publishers: organization `SneppX`, repository `vstodo`, workflow filename `release.yml`; and organization `SneppX`, repository `vstodo`, workflow filename `npm-publish.yml`. Allow direct `npm publish` for both. Both workflows grant `id-token: write`. Then set the GitHub repository variable `NPM_TRUSTED_PUBLISHING` to `true`. The publisher uses Node.js 24 and npm 11.5.1 or later. npm generates provenance automatically for trusted publishing from this public GitHub repository.

**Initial publication / fallback**

For the initial publication, create a short-lived npm granular access token restricted to package `vstodo`, with read/write publish permission and bypass-2FA enabled only if your npm account requires it. Add it as the GitHub repository secret `NPM_TOKEN`. After the first successful publication, configure both OIDC trusted publishers, set `NPM_TRUSTED_PUBLISHING=true`, and revoke the bootstrap token. Direct publishing with bypass-2FA tokens is scheduled for deprecation in January 2027, so use the token only to bootstrap the package and switch to OIDC promptly. If neither authentication method is configured, the workflow validates the package and release but safely defers publication.

The Release workflow dispatches npm publication after all platform assets and the complete checksum manifest are uploaded. The npm workflow can also be started manually with a release tag. It skips versions already present on npm and safely defers when authentication is not configured.
