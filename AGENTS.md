# Agent context

Go Terraform provider for Dockhand, published as `kalebharrison/dockhand`. Every merge to `main` can reach users, so keep `main` releasable.

## Rules

- Never commit secrets, Terraform state, or local machine config. No real host names or addresses in examples.
- Match the existing Go and Terraform provider patterns. Keep each change to one problem.
- Follow `docs/CODING_STANDARDS.md` when touching provider code.

## Making a change

1. Branch from `main`, for example `fix/<slug>` or `feat/<slug>`.
2. Run `./scripts/verify.sh --quality`.
3. Open a pull request with a Conventional Commits title. Link the issue with `Related to #N` while the reporter still has to retest, or `Fixes #N` to close it on merge.
4. Merge when the required checks pass. The release then publishes by itself.

GitHub Actions does the Dockhand watching, full validation and publishing. See `docs/CI_AND_RELEASE.md`. Acceptance tests and endpoint probes need a Dockhand and run there.
