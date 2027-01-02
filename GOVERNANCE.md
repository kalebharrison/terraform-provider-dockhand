# Governance

## Model

This project follows a **maintainer + CI** model:

- **GitHub Actions** watches Dockhand, runs acceptance/security CI, and publishes releases.
- **Maintainers** triage issues and land fixes.
- Dependabot updates merge themselves once the required checks pass.

See `docs/CI_AND_RELEASE.md` and `AGENTS.md`.

## Decision process

1. Open or link an issue.
2. Land a PR through protected-branch required checks.
3. **Release** publishes by itself once the release gate is green. It can also be run by hand.

Ops-only human work: secrets rotation, org/branch settings, security advisories.
