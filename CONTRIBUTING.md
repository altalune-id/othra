# Contributing

Read [AGENTS.md](AGENTS.md) first: the rules and the gates every change follows.

## Dev setup

Requirements:

- Go 1.26.12
- Node 24.15 or newer
- pnpm 10 (`corepack enable` picks the version pinned in `package.json`)
- Docker, for local dependencies and the integration tests

Steps:

1. Clone the repo and install the JavaScript dependencies. This also installs the git hooks.

   ```sh
   git clone https://github.com/altalune-id/othra.git && cd othra
   corepack enable
   pnpm install
   ```

2. Turn on signed commits and the commit template. Pushes with unsigned commits are refused (see
   [.husky/README.md](.husky/README.md)).

   ```sh
   git config commit.gpgsign true
   git config commit.template .gitmessage.txt
   ```

3. Start Postgres, Redis, NATS, Garage and Mailpit. On its first start the dev Postgres creates the Othra roles (see
   [database roles](docs/deployment.md#database-roles)). To start only the database, add `postgres` to the command.

   ```sh
   docker compose -f compose.dev.yaml up -d
   ```

   The dev stack is the Compose project `othra-dev`, with its own volumes. A Postgres volume that has no roles yet is
   not provisioned again: run `scripts/db/provision.sh` against it, or drop it with
   `docker compose -f compose.dev.yaml down -v` (this deletes the dev data).

4. Create your config. `config.example.yml` already points at the dev Postgres as `othra_service` and
   `othra_migrator`; generate the two secrets with `openssl rand -hex 32`.

   ```sh
   cp config.example.yml config.yml
   ```

   Every key can also be set from the environment: see `.env.example` and the full list in `config.reference.yml`.

5. Build the embedded UI (console, MCP views, sign-in page assets; the console and sign-in assets also get brotli and
   gzip copies), then run the server.

   ```sh
   make ui
   make run
   ```

6. Open the one-time install link printed in the log, create the first owner account, and you land in the console at
   `http://localhost:5150/console/`.

To run the whole stack in containers: `docker compose -f compose.dev.yaml --profile app up -d --build`. To build the
image alone: `docker build -t othra .`. It runs `serve` by default; pass any other command after the image name, for
example `docker run --rm othra version`.

### Everyday commands

| Command                      | What it does                                                         |
| ---------------------------- | -------------------------------------------------------------------- |
| `make check`                 | vet, every linter, unit tests                                        |
| `make cover`                 | unit + integration tests; fails when a package is under 85% coverage |
| `make ui-test`               | UI tests                                                             |
| `make generate`              | regenerate protos, MCP tools, scopes, error codes and templ views    |
| `make fmt` / `pnpm lint:fix` | format Go / fix JS, TS, Vue, JSON, Markdown and CSS                  |
| `make help`                  | every target                                                         |

## Commits

Conventional Commits, one line (`feat(scope): …`), signed. Work on a branch and open a pull request.

## Releasing

Two workflows publish:

- `.github/workflows/dev.yml`: every push to `main` builds the image and pushes `othra:edge` to GHCR.
- `.github/workflows/release.yml`: a `v*.*.*` tag runs GoReleaser. It builds the embedded UI (`make ui`), linux and
  darwin binaries for amd64 and arm64, tar.gz archives, `checksums.txt` with a cosign bundle, SBOMs, a provenance
  attestation and the signed `ghcr.io/altalune-id/othra` image.

A release also carries the Compose install files: `compose.yaml`, `compose.env.example` with `OTHRA_VERSION` pinned
to the release's minor line (the exact version for a prerelease), `othra-db.tar.gz` (`scripts/db`) and
`docs/install-with-ai.md`.

CI runs `scripts/release/selfcheck.sh`, `goreleaser check` and a snapshot release on every PR, and the
`compose-quickstart` job: it builds the image and runs `scripts/verify-compose-quickstart.sh`, the README quick start,
until the one-time install link creates the first owner. To run it locally, build the image first:

```sh
docker build -t ghcr.io/altalune-id/othra:quickstart .
scripts/verify-compose-quickstart.sh quickstart
```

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

To check a published release, see [verify a release](docs/deployment.md#verify-a-release).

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
