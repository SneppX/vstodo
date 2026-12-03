# Contributing to VSTodo

Thank you for your interest in contributing to VSTodo!

## Getting Started
1. Fork the repository.
2. Clone your fork.
3. Create a feature branch.
4. Make your changes.
5. Run the available tests.
6. Submit a Pull Request.

## Development Guidelines
- Write clean, readable Go code.
- Follow the existing architecture.
- Add tests for new functionality.
- Update documentation when needed.
- Avoid unnecessary dependencies.
- Never commit binaries or local repository data.

## Commit Messages
Use descriptive commit messages:
- feat: add new functionality
- fix: resolve a bug
- docs: update documentation
- test: add tests
- refactor: improve code structure

## Bug Reports
Include a description, reproduction steps, expected behavior, actual behavior, and relevant error messages.

## Feature Requests
Explain the problem, proposed solution, and expected benefits.

## Pull Requests
Keep changes focused, explain your modifications, and ensure relevant tests pass.

## Maintainer Release Process

VSTodo releases are never published automatically when a tag is pushed. A maintainer must explicitly authorize each release:

1. Confirm the release commit is on `main` and all required CI checks pass.
2. Create and push an annotated semantic-version tag, such as `v1.2.3`.
3. In GitHub Actions, open the **Release** workflow and select that exact tag as the workflow ref.
4. Enter the same tag in `release_tag` and set `authorize_release` to `true`.
5. Confirm the authorization job verifies the annotated tag and that its commit is reachable from `main` before any assets are published.

Pushing a tag alone does not publish a release. Do not dispatch the workflow from a branch or authorize a tag that is not on `main`.

## Code of Conduct
Be respectful, constructive, and professional.

## License
By contributing, you agree that your contributions are provided under the project's Apache License 2.0.

---
Thank you for helping build VSTodo!
