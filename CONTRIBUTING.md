# Contributing

Thanks for contributing to `terraform-provider-dockhand`.

## Workflow

1. Open or identify a GitHub issue for the change.
2. Create a branch from `main`.
3. Make focused changes and include tests.
4. Open a pull request that links the issue in the body:
   - `Fixes #123` closes it on merge.
   - `Related to #123` keeps it open until the reporter has retested.
5. Wait for CI to pass before merge.
6. Merge to `main`.
7. The release publishes by itself once Go CI and Security pass on `main`.

Operational details and release flow: `docs/MAINTENANCE_PLAYBOOK.md` and `docs/CI_AND_RELEASE.md`.

Coding standards for provider changes: `docs/CODING_STANDARDS.md`.

## First-time setup

```bash
git clone https://github.com/kalebharrison/terraform-provider-dockhand.git
cd terraform-provider-dockhand
./scripts/verify.sh --quality
```

Requires the Go version in `go.mod` or newer. For acceptance tests you also need Docker and Terraform; see `docs/LOCAL_DEV.md` and `docs/MAINTENANCE_PLAYBOOK.md`.

Branch names: `fix/<slug>`, `feat/<slug>`, `docs/<slug>`.

## Glossary

| Term | Meaning |
|------|---------|
| **Dockhand** | The container management platform this provider configures |
| **Hawser** | Dockhand's agent that connects remote Docker hosts (`connection_type = "agent"`) |
| **DinD** | Docker-in-Docker; used in CI acceptance harness for isolated Docker environments |
| **Acceptance harness** | `scripts/run-acceptance-harness.sh` — spins up Dockhand + DinD for `TestAcc*` tests |
| **Manifest** | `acceptance_manifest.json` — maps each provider resource/data source to an acceptance test |

## Required PR Content

- A clear summary of behavior changes.
- Linked issue in PR body (`Fixes #...` or `Related to #...`).
- Validation evidence (`go test ./...`, acceptance tests when applicable).

## Local validation (optional)

Routine work does not require a local Dockhand. See `docs/CI_AND_RELEASE.md`.

```bash
./scripts/verify.sh --quality
```

Dockhand-dependent checks run in CI. Debug-only locally when investigating failures:

```bash
./scripts/verify.sh --acceptance --test-regex 'TestAcc(<targeted-regex>)'
./scripts/verify.sh --endpoint-probe
```

## CI failures

When a GitHub Actions job fails:

1. Open the failed workflow run and read the job log (for acceptance, download `*-logs-*` artifacts when present).
2. Re-run via `workflow_dispatch` when appropriate.
3. Local reproduction is optional — not required before merge when CI passes on retry.
4. Re-open a PR with a fix, or re-run the failed workflow when flaky.

List PR checks from the CLI: `gh pr checks <number>`.

## Release Notes

- User-visible behavior changes should be called out in the PR.
- The **Release** workflow builds, signs and publishes the artifacts.

## Security

- Never commit secrets, API tokens, private keys, or local override files.
- Use environment variables or a local `.env` file for Dockhand credentials. See `.env.example` for variable names; `.env` is gitignored.
- Do not commit Terraform state (`.tfstate`), `*.tfvars` with real values, or local CLI override files (`.terraformrc*`).
- CI workflows use throwaway test credentials for ephemeral containers — not real Dockhand instances.
- Report security vulnerabilities privately via [SECURITY.md](SECURITY.md) (GitHub Security Advisories preferred). Do not file public issues for security bugs.
