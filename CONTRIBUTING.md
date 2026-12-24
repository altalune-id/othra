# Contributing

## Releasing

Two workflows publish:

- `.github/workflows/dev.yml`: every push to `main` builds the image and pushes `othra:edge` to GHCR.
- `.github/workflows/release.yml`: a `v*.*.*` tag runs GoReleaser. It builds the embedded UI (`make ui`), linux and
  darwin binaries for amd64 and arm64, tar.gz archives, `checksums.txt` with a cosign bundle, SBOMs, a provenance
  attestation and the signed `ghcr.io/altalune-id/othra` image.

CI runs `scripts/release/selfcheck.sh`, `goreleaser check` and a snapshot release on every PR.

Releases come from release-please (`.github/workflows/release-please.yml`, `release-please-config.json`,
`.release-please-manifest.json`):

1. Every push to `main` or a `release/*` branch updates one release PR, "chore(<branch>): release X.Y.Z". It holds the
   next version from the Conventional Commits since the last release (`fix` gives a patch; `feat` and breaking changes
   give a minor before 1.0), the `CHANGELOG.md` entry and the bump of `version/VERSION`.
2. Merging that PR releases. release-please, as the `altalune-release` GitHub App, creates the tag `vX.Y.Z` and a draft
   release with the changelog.
3. The tag runs `release.yml`. GoReleaser fills the draft and publishes it.

Before merging a release PR:

```sh
go mod tidy -diff && make check && make cover
make vulncheck
```

To force a version, put `Release-As: X.Y.Z` in a commit body on the target branch. A hand-pushed `vX.Y.Z` tag still
releases, without the release PR's changelog.

To build a tag again after a failed run, run `release.yml` by hand with its `tag` input. Only an unpublished tag can be
rebuilt: the workflow refuses a published release before it builds anything, so fix forward with a new version. If only
the deploy job failed, use "Re-run failed jobs".

### Which tags move

| Tag                              | Moves when the release is                          |
| -------------------------------- | -------------------------------------------------- |
| `:X.Y.Z`                         | always                                             |
| `:X.Y`                           | the newest patch of its line, and not a prerelease |
| `:latest`, GitHub "latest", prod | the newest release of all, and not a prerelease    |

A fix for an older line goes to a `release/X.Y` branch cut from its last tag; release-please opens that branch's own
release PR. Prereleases (`v0.2.0-rc.1`) are marked by `prerelease: auto`. Never re-tag or delete a published version.
Ship a fix in a new version.

### Verify a release

```sh
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/altalune-id/othra/\.github/workflows/release\.yml@refs/' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' checksums.txt
sha256sum --check --ignore-missing checksums.txt
cosign verify ghcr.io/altalune-id/othra:<version> \
  --certificate-identity-regexp '^https://github.com/altalune-id/othra/\.github/workflows/release\.yml@refs/' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com'
gh attestation verify othra_<version>_linux_amd64.tar.gz --repo altalune-id/othra
```

### Deploy

After a release of the newest line, the `deploy` job in `release.yml` points the service at `:<version>`. The job runs in
the GitHub environment `prod` and does nothing until that environment sets `DEPLOY_TARGET`.
`scripts/deploy/deploy.sh <service> <image:tag>` runs the matching adapter, so it also works by hand. The `railway`
adapter waits up to 15 minutes and fails unless the deployment succeeds.

| `DEPLOY_TARGET` | Environment variables                                         | Environment secrets |
| --------------- | ------------------------------------------------------------- | ------------------- |
| `railway`       | `DEPLOY_SERVICE` (default `othra`)                            | `RAILWAY_TOKEN`     |
| `ecs`           | `AWS_ROLE_ARN`, `AWS_REGION`, `ECS_CLUSTER`, `DEPLOY_SERVICE` | none                |

`RAILWAY_TOKEN` is a Railway project token for the target project and environment. The ECS role trusts GitHub OIDC for
this repository and may describe and update the service and register task definitions. The deploy changes only the image:
variables and secrets stay with the platform.

### Owner setup

1. Install the `altalune-release` GitHub App on this repository.
2. Give the repository access to the organization variable `RELEASE_APP_ID` and the organization secret
   `RELEASE_APP_PRIVATE_KEY`.
3. Add the `release-tags` ruleset for `refs/tags/v*` (restrict creation, update and deletion), with bypass for
   Repository admin and the App.
4. Create the `prod` environment with the variable `DEPLOY_TARGET` and the secret `RAILWAY_TOKEN`. Set `DEPLOY_SERVICE`
   when the service name differs from `othra`.
