# VSTodo npm wrapper

The vstodo npm package is a lightweight distribution wrapper for the native VSTodo Go CLI. It is not a JavaScript implementation of the version-control engine.

## Installation

Install VSTodo globally:

~~~sh
npm install -g vstodo
vstodo --help
vstodo --version
~~~

The package supports Windows, macOS and Linux on x64 and ARM64. On the first CLI invocation, the wrapper downloads the matching native executable from the official GitHub release and verifies it against that release's SHA-256 manifest.

The package deliberately does not use npm lifecycle scripts. This avoids install-script approval prompts and works with npm configurations that block package lifecycle scripts by default.

## Updating

For an npm-managed installation:

~~~sh
vstodo --update
vstodo --update --check
~~~

The first command updates the global npm package and downloads its matching verified native binary. The second checks GitHub Releases without changing the installation.

For native Windows, macOS and Linux package installations, the native CLI selects the matching installer or package manager when automatic updates are supported. Unsupported installation methods receive the official release page instead of having files overwritten blindly.

## Installation security

The native installer:

1. Validates the requested release version and repository coordinate.
2. Downloads the release's checksums.txt manifest over HTTPS.
3. Downloads the matching platform archive from the official GitHub release.
4. Verifies the archive's SHA-256 digest before extraction.
5. Refuses untrusted or non-HTTPS redirects, enforces redirect and download-size limits, and applies a request timeout.
6. Confirms the expected VSTodo executable exists before completing installation.

The checksum manifest and archive are distributed by the same GitHub release. SHA-256 verification protects against corruption and mismatched assets; it does not replace signed release provenance. Native release packages are not currently code-signed or notarized.

## Development

Version 0.0.0 is reserved for development and skips the binary download. The wrapper tests use Node's built-in test runner:

~~~sh
node --test install.test.js
npm pack --dry-run --ignore-scripts
~~~

The package has no runtime npm dependencies. The install script uses Node.js built-ins and the platform's archive extraction utilities.

## Publishing

Publishing is handled by .github/workflows/npm-publish.yml. It validates the release tag, package version, required platform archives, complete checksum manifest, npm tests, and package contents before publishing. It does not run package lifecycle scripts while publishing. The Release workflow dispatches the npm publisher only after every platform installer and the complete checksum manifest have been uploaded. The npm workflow can also be started manually with a release tag. It skips an already-published version and safely defers when publisher authentication is missing.

**Preferred authentication: npm trusted publishing (OIDC)**

npm requires the package to exist before trusted publishing can be configured. After the first version is published, open the package settings and add two GitHub Actions trusted publishers: organization SneppX, repository vstodo, workflow filename release.yml; and organization SneppX, repository vstodo, workflow filename npm-publish.yml. Allow direct npm publish for both. Both workflows grant id-token: write. Then set the GitHub repository variable NPM_TRUSTED_PUBLISHING to true. The publisher uses Node.js 24 and npm 11.5.1 or later. npm generates provenance automatically for trusted publishing from this public GitHub repository.

**Initial publication / fallback**

For the initial publication, create a short-lived npm granular access token restricted to package vstodo, with read/write publish permission and bypass-2FA enabled only if your npm account requires it. Add it as the GitHub repository secret NPM_TOKEN. After the first successful publication, configure both OIDC trusted publishers, set NPM_TRUSTED_PUBLISHING=true, and revoke the bootstrap token. Direct publishing with bypass-2FA tokens is scheduled for deprecation in January 2027, so use the token only to bootstrap the package and switch to OIDC promptly. If neither authentication method is configured, the workflow validates the package and release but safely defers publication.
