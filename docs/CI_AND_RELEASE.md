# CI and release

Two loops with one exit: a tested release.

| Workflow | Role |
|----------|------|
| Go CI | Lint, unit tests, build, shellcheck, actionlint |
| Acceptance CI | Dockhand and Docker-in-Docker subset on pull requests |
| Security | Secret scan, CodeQL for Go and workflows, govulncheck, dependency review |
| PR Policy | Conventional title, a linked issue, and the file limits for `claude/` branches |
| Dockhand Compat | Watches Dockhand; full acceptance, endpoint probe, API drift |
| Compat Reports Sync | Commits the refreshed reports after a green Compat run |
| Merge dependency update | Merges Dependabot pull requests once checks pass |
| Release, Release Artifacts | Gate, signed build, publish, changelog |
| Maintenance | Weekly cleanup of automation branches and runs older than 14 days; release secret check |

Actions are pinned to commits, and Dependabot moves the pins. Workflows use the latest patch of the previous Go release (`oldstable`), so Go security fixes need no edit here and the scanners have had time to support it. `go.mod` only sets the minimum.

## Loop A — Dockhand changes

1. **Dockhand Compat** polls Docker Hub every 6 hours.
2. A new image or provider change (or the nightly run at `02:43` UTC) → full `TestAcc` + endpoint probe + webui/docs audits.
3. Nightly and `strict_drift=true` dispatch fail on new relevant API routes (`API_DRIFT_FAIL_ON_NEW`).
4. Failures open a `compatibility` issue with what broke.
5. Green validate uploads reports → **Compat Reports Sync** refreshes `docs/reports/`.

## Loop B — People issues

1. Open/fix GitHub issues as usual.
2. Implement in a PR with `Fixes #N`, or `Related to #N` to keep the issue open for a retest (enforced by **PR Policy**).
3. **Go CI** + **Acceptance CI** + **Security** must pass.
4. Merge labels linked issues `awaiting-release`.
5. After **Go CI** and **Security** both succeed on that `main` push, **Release** publishes. Changelog cuts and compatibility-report refreshes do not publish again.

## Daily Claude task

A scheduled Claude task runs in the cloud each morning and works both loops: it fixes open issues, adds new Dockhand features, and replies to reporters after the release. It pushes `claude/` branches and merges its own pull requests once every check passes.

**Automation change limits** fails when such a branch changes workflows, release scripts, dependencies or project rules. Those wait for the maintainer, as do breaking changes.

## Release

1. **Release** workflow updates the Release Drafter draft on every `main` push.
2. A user-fix or dependency merge publishes itself once Go CI and Security are green. **Actions → Release → Run workflow** still publishes on demand.
   A weekly run on Tuesday publishes dependency updates, because merges made by GitHub's own token do not start other workflows.
3. Gate (`scripts/release_gate_check.py --mode tag`) requires:
   - Go CI, Security, Dockhand Compat green
   - No blocking open compatibility issues (merged `Fixes #` counts as resolved)
   - A Release Drafter draft that is not yet published
   - `awaiting-release` issues **or** commits on `main` since the latest tag, not counting changelog cuts and report refreshes
4. On success: **Release Artifacts** publishes GPG-signed zips; housekeeping labels issues and cuts `CHANGELOG.md`; release comments are posted on linked issues.

```bash
gh workflow run release.yml --ref main
./scripts/release_gate_check.py --mode tag --json   # debug only
```

## Local checks

```bash
./scripts/verify.sh --quality
```

Full Dockhand acceptance is CI-only by default.
