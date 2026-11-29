# Changelog

## 0.2.1

- Fix global help so it works from outside a VSTodo repository.
- Add command-specific help and expose the existing repository integrity checker as vstodo fsck.
- Add vstodo --update with GitHub stable-release discovery, platform installer selection and SHA-256 verification.
- Remove npm lifecycle-script dependency; the npm wrapper installs the native binary lazily on first use.
- Add npm-managed update support through vstodo --update.
- Publish Windows x64 and ARM64 EXE/MSI installer assets and refresh website installation guidance.
