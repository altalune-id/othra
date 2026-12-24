<div align="center">

<img src="internal/web/static/altalune-logo.png" width="72" alt="Altalune logo">

# Othra

[![CI](https://github.com/altalune-id/othra/actions/workflows/ci.yml/badge.svg)](https://github.com/altalune-id/othra/actions/workflows/ci.yml)
[![CodeQL](https://github.com/altalune-id/othra/actions/workflows/codeql.yml/badge.svg)](https://github.com/altalune-id/othra/actions/workflows/codeql.yml)
[![Release](https://img.shields.io/github/v/release/altalune-id/othra?sort=semver)](https://github.com/altalune-id/othra/releases/latest)
[![Image](https://img.shields.io/badge/image-ghcr.io%2Faltalune--id%2Fothra-2496ED?logo=docker&logoColor=white)](https://github.com/altalune-id/othra/pkgs/container/othra)
[![Go](https://img.shields.io/github/go-mod/go-version/altalune-id/othra)](go.mod)
[![License](https://img.shields.io/github/license/altalune-id/othra)](LICENSE)

Branded sign-in for your apps and your AI. Add Google and magic-link sign-in with your own logo, and protect your APIs
and MCP servers with OAuth 2.1 and OpenID Connect.

[Website](https://altalune.id/othra) · [Hosted](https://othra.altalune.id) ·
[Releases](https://github.com/altalune-id/othra/releases) · [Docs](docs/README.md)

</div>

## Features

- **An issuer per project**: each project has its own `/p/<handle>` with its own end users, branding and upstream
  providers.
- **Sign-in pages**: magic link and Google (with your own Google OAuth client), an account picker and an end-user
  portal. Uploading your logo needs [S3 file storage](docs/deployment.md#file-storage-s3).
- **OAuth 2.1 and OpenID Connect**: authorization code, token, userinfo, revocation, introspection (RFC 7662) and
  RP-initiated logout.
- **Clients**: registered clients and Client ID Metadata Documents, which MCP clients use.
- **APIs and MCP servers**: register them as resource servers, verified through RFC 9728 metadata.
- **Libraries**: [`oidcrp`](https://github.com/altalune-id/oidcrp) for Go apps that sign users in,
  [`oauthrs`](https://github.com/altalune-id/oauthrs) for Go APIs that check tokens.
- **Teams**: organizations, projects, members, invites, API keys, personal tokens and signed webhooks.
- **Console, API, MCP and CLI**: everything runs from one Go binary.

## Quick start

A trial on your own machine. Needs Docker with Compose v2, `openssl`, `curl` and `tar`. No mail server is needed.

```bash
mkdir -p othra && cd othra
base=https://github.com/altalune-id/othra/releases/latest/download
curl -fsSLO "$base/compose.yaml"
curl -fsSL "$base/othra-db.tar.gz" | tar -xzf -
test -e .env || {
  curl -fsSL -o .env "$base/compose.env.example"
  for key in OTHRA_HTTP_STATE_SECRET OTHRA_SECRETS_ENCRYPTION_KEY POSTGRES_PASSWORD \
    DB_MIGRATOR_PASSWORD DB_SERVICE_PASSWORD; do
    echo "$key=$(openssl rand -hex 32)" >> .env
  done
}
docker compose up -d --wait
docker compose logs othra | grep 'install?token='
```

Open the one-time install link from that last line and create the first owner. You land in the console at
<http://localhost:5150/console/>.

Keep `.env` safe, and never change the encryption key in it. This trial sets `OTHRA_ENV=development` and listens on
`127.0.0.1` only. **Development mode is for this machine only and must not be exposed**: it prints emails, sign-in
links included, to the log. Before real use, follow
[going to production](docs/deployment.md#going-to-production): it needs a public `https://` URL and mail.

### Set up with an AI agent

Paste this into Claude Code, Codex, Cursor or another coding agent:

```text
Set up Othra on this machine with Docker Compose.
Fetch and follow https://github.com/altalune-id/othra/releases/latest/download/install-with-ai.md
Ask me before installing software, changing ports or writing files outside ./othra.
Generate the secrets locally, never print them, and never overwrite an existing .env.
Finish by showing `docker compose ps`, the health check result and the URL to open.
```

## Use it in your app

In the console, create a project and a client. Point your app's OpenID Connect library at the project's issuer:

```text
https://othra.altalune.id/p/<handle>        # hosted
<your base URL>/p/<handle>                  # self-hosted
```

The issuer in your app's config must equal it exactly, character for character: no trailing slash, same scheme, host
and port. Discovery is at `<issuer>/.well-known/openid-configuration`.

## Connect your AI (MCP)

Othra serves admin tools over the Model Context Protocol at `<base URL>/mcp`. Set `OTHRA_MCP_ENABLED=true`, create an
API key in the console, and keep the key in an environment variable, never on a command line. In `.mcp.json` the agent
expands the variable when it connects:

```json
{
  "mcpServers": {
    "othra": {
      "type": "http",
      "url": "https://id.example.com/mcp",
      "headers": { "Authorization": "Bearer ${OTHRA_MCP_KEY}" }
    }
  }
}
```

MCP clients can also sign a person in with OAuth instead of a key: see
[sign in to MCP with OAuth](docs/deployment.md#sign-in-to-mcp-with-oauth). On the server itself, `othra mcp` serves
a smaller set of tools over stdio, without a key. Whatever an agent reads through these tools
goes into its model's context.

## Other ways to run

- **Docker image, your own Postgres.** Create the [database roles](docs/deployment.md#database-roles), then run
  `ghcr.io/altalune-id/othra` with the settings that [`compose.yaml`](compose.yaml) sets for the `othra` service.
- **Binary.** Download the archive for Linux or macOS from
  [Releases](https://github.com/altalune-id/othra/releases/latest) and run `./othra serve` with the same settings.
- **From source.** See [dev setup](CONTRIBUTING.md#dev-setup).

## Upgrade

Back up `.env` and the `pgdata` volume. Set `OTHRA_VERSION` in `.env` to `latest`, a minor line (`0.1`) or an exact
release (`0.1.0`). Fetch the new `compose.yaml` and database scripts, then restart:

```bash
base=https://github.com/altalune-id/othra/releases/latest/download
curl -fsSLO "$base/compose.yaml"
curl -fsSL "$base/othra-db.tar.gz" | tar -xzf -
docker compose pull && docker compose up -d --wait
```

Migrations run on start. Before 1.0, a release may change config: read the
[release notes](https://github.com/altalune-id/othra/releases).

## Configuration

Add any setting to `.env`, then run `docker compose up -d` again.

| Setting                   | Keys                                                                                |
| ------------------------- | ----------------------------------------------------------------------------------- |
| Image tag                 | `OTHRA_VERSION`                                                                     |
| Host address and port     | `OTHRA_PORT` (default `127.0.0.1:5150`), with `OTHRA_HTTP_BASE_URL`                 |
| Development or production | `OTHRA_ENV`                                                                         |
| Public URL                | `OTHRA_HTTP_BASE_URL`                                                               |
| Email                     | `OTHRA_MAIL_DRIVER`, `OTHRA_MAIL_FROM`, `OTHRA_MAIL_SMTP_*` or `..._RESEND_API_KEY` |
| MCP server                | `OTHRA_MCP_ENABLED`, `OTHRA_MCP_CLIENT_HOSTS`                                       |
| File uploads              | `OTHRA_STORAGE_DRIVER=s3` and `OTHRA_S3_*`                                          |
| Queue                     | `OTHRA_QUEUE_ENABLED` and `OTHRA_NATS_*`                                            |
| Shared rate limits        | `OTHRA_RATE_LIMIT_DRIVER=redis` and `OTHRA_REDIS_URL`                               |

Every key and its default: [`.env.reference`](.env.reference). The stack, database roles, queue, storage, signing
keys, break-glass commands and MCP OAuth: [deployment](docs/deployment.md).

## Contributing

Dev setup, gates and releases: [CONTRIBUTING.md](CONTRIBUTING.md). Rules for contributors and AI coding agents:
[AGENTS.md](AGENTS.md). Architecture and how-to recipes: [docs](docs/README.md).

## License

[Apache License 2.0](LICENSE). See [NOTICE](NOTICE).
