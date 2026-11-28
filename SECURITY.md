# Security Policy

VSTodo is under active development. Security fixes are prioritized for the latest published release and the current main branch.

## Reporting a vulnerability

Please do not publish exploitable vulnerabilities, credentials, private repository data, or weaponized proof-of-concept code in a public issue.

If GitHub's private vulnerability reporting is available in the repository's Security tab, use it to submit a report. If it is not available, contact the SneppX maintainers privately through the GitHub organization before disclosing the issue publicly.

Include, where possible:

- The affected VSTodo version, commit, operating system, and architecture.
- The component or command affected.
- Clear reproduction steps and the expected versus actual behavior.
- The security impact and any known prerequisites.
- A minimal proof of concept or sanitized logs that do not expose secrets.

Maintainers will review reports, assess impact, and coordinate a fix and disclosure. There is currently no formal bug bounty program.

## Areas of particular interest

- Malformed Git objects, packfiles, indexes, refs, and remote protocol responses.
- Path traversal, symlink handling, and unsafe filesystem operations.
- Credential handling, authentication headers, and HTTP redirect behavior.
- Repository corruption, interrupted writes, concurrent ref updates, and data loss.
- Installer integrity, archive extraction, and package distribution.

## Safe testing

Use disposable repositories and test remotes when evaluating untrusted input. Keep independent backups of important repositories. Do not test destructive payloads against systems or repositories you do not own or have permission to assess.
