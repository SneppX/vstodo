# VSTodo npm wrapper

The vstodo npm package is a small distribution wrapper for the native VSTodo Go CLI. It is not a JavaScript implementation of the version-control engine.

## Installation

After the package has been published to npm:

```sh
npm install --global vstodo
vstodo --help
```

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

Publishing is a separate, manually triggered operation. The workflow validates the release tag, package version, required platform archives, checksum manifest, npm tests, and package contents before publishing. It does not run the package's postinstall script while publishing.

**Preferred authentication: npm trusted publishing (OIDC)**

1. On npmjs.com, open the `vstodo` package settings and add a GitHub Actions trusted publisher.
2. Set the organization to `SneppX`, repository to `vstodo`, and workflow filename to `npm-publish.yml`.
3. Allow direct `npm publish` for this trusted publisher.
4. The workflow uses Node.js 22 and npm 11.5.1 or later, with short-lived OIDC authentication and automatic provenance when the package is public.

**Fallback authentication**

If trusted publishing is not configured, create a narrowly scoped npm publish token and store it as the repository secret `NPM_TOKEN`. Prefer OIDC because it avoids a long-lived write credential.

After the matching GitHub Release is published, run the **Publish npm package** workflow manually with its release tag. The workflow is defined in `.github/workflows/npm-publish.yml`. Do not publish a package until the matching release assets exist and the package version matches them.
