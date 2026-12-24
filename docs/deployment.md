# Deployment

The quick start is in the [README](../README.md#quick-start). This page holds what comes after it.

## Compose stack

`compose.yaml` runs two containers: Othra and Postgres 17. It needs no Redis, NATS, S3 or, for a local trial, mail.

- On its first start Postgres creates the database roles with `./db/initdb.sh`, so the `db/` folder (from
  `othra-db.tar.gz`) sits next to `compose.yaml`. In a clone of this repository, make it with
  `tar -czf - -C scripts db | tar -xzf -`.
- `.env` holds the secrets and database passwords. The roles are created once: changing a password in `.env` later
  does not change it in Postgres. To rotate one, run `scripts/db/provision.sh` against the database with the new
  values, then `docker compose up -d`.
- Never change `OTHRA_SECRETS_ENCRYPTION_KEY`: it seals every project's signing keys.
- Back up `.env` and the `pgdata` volume together.
- The Postgres superuser password never reaches the Othra container.

## Going to production

`compose.env.example` starts in development mode. **Development mode is for this machine only and must not be
exposed.** It relaxes these rules, all of which production enforces:

| In development                                                                   | In production                                                                |
| -------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `mail.driver: console` prints emails, sign-in links included, to the log         | refused: `smtp` or `resend`                                                  |
| with the console driver, queued emails may be stored unencrypted                 | always sealed                                                                |
| `mail.smtp.tls: none`                                                            | refused: `starttls` or `implicit`                                            |
| `http.baseURL` may be unset or `http://`                                         | required, `https://`                                                         |
| `http.stateSecret` may be unset                                                  | required                                                                     |
| error responses can carry the underlying cause                                   | cause withheld                                                               |
| webhook endpoints may be `http://`, and deliveries may reach private addresses   | `https://` only, private addresses refused unless `outbox.allowPrivateHosts` |
| `storage.publicBaseURL` may be `http://`; `storage.driver: memory` is accepted   | `https://`; `memory` refused                                                 |
| `db.rls.allowBypass` may turn the row-level security role check into a warning   | refused                                                                      |
| `upstreams.google.issuerOverride`, `upstreams.allowPrivateHosts`                 | refused                                                                      |
| `oauth.cimd.allowPrivateHosts`, `resourceServers.verification.allowPrivateHosts` | refused                                                                      |
| no warning for `http.cookieSecure: false` or the built-in terms and privacy      | both warned at start                                                         |

To switch to production, set in `.env`:

1. `OTHRA_ENV=production`.
2. `OTHRA_HTTP_BASE_URL=https://id.example.com`, behind an HTTPS reverse proxy. Pick it before the first client signs
   in: every issuer is this URL plus `/p/<handle>`.
3. Mail: `OTHRA_MAIL_DRIVER=smtp` with `OTHRA_MAIL_FROM` and `OTHRA_MAIL_SMTP_*`, or `resend` with
   `OTHRA_MAIL_RESEND_API_KEY`.
4. So rate limits count real clients and not the proxy: `OTHRA_HTTP_CLIENT_IP_HEADER` (a header your proxy
   overwrites), or `OTHRA_HTTP_TRUSTED_PROXY_HOPS`.
5. Terms and privacy: the built-in pages name altalune.id as the operator. Set `OTHRA_COMPLIANCE_TERMS_URL` and
   `OTHRA_COMPLIANCE_PRIVACY_URL` to your own pages. While a built-in page is served, `OTHRA_COMPLIANCE_CONTACT_EMAIL`
   names the contact on it; `mode: cloud` refuses to start without it.
6. Remove any development-only key from the table above that you set.

Without `OTHRA_ENV`, `compose.yaml` runs in production and refuses to start until these are set.

## Database roles

Othra's tenant tables use Postgres row-level security, so the app connects as a role that cannot bypass it.
`scripts/db/provision.sh` creates the database and three roles on any Postgres (self-hosted, RDS, Neon and others).

| Role             | Attributes         | Used by                                              | Purpose                                                                                   |
| ---------------- | ------------------ | ---------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `othra_owner`    | NOLOGIN, BYPASSRLS | `postgres.migrator.role` (the migrator's `SET ROLE`) | owns the schema, the tables and the `SECURITY DEFINER` lookups; nobody logs in as it      |
| `othra_migrator` | LOGIN, NOBYPASSRLS | `postgres.migrator.dsn`                              | runs migrations as the owner; use a direct (not pooled) connection                        |
| `othra_service`  | LOGIN, NOBYPASSRLS | `postgres.dsn` (and `postgres.reader.dsn`)           | the running app; reads and writes rows under row-level security, owns nothing, no members |

```sh
ADMIN_URL='postgres://admin:...@db.example.com:5432?sslmode=require' \
MIG_PW=gen SVC_PW=gen scripts/db/provision.sh
```

- The admin needs `CREATEROLE` and either `SUPERUSER` or `BYPASSRLS`, because it hands `BYPASSRLS` to `othra_owner`.
- Run it without the variables to be asked for each value. It is safe to re-run, and a re-run sets the passwords you pass and repairs role attributes and grants.
- `gen` creates a password and writes it to `othra-db-credentials.env` (mode 0600). Passwords are never printed.
- `SCHEMA` and `TABLE_PREFIX` must match `postgres.schema` and `postgres.tablePrefix`.
- It ends by running `scripts/db/verify.template.sql`, which fails loudly on any drift; it prints the command to run that check again later.
- The app logs in as `othra_service` directly; Othra never runs `SET ROLE` on the app pool, because behind a transaction-mode pooler it would not stick. `postgres.role` is optional: when set, it names the role the DSN must log in as, and boot refuses any other.
- At boot, after migrating, Othra refuses to start if its role can bypass row-level security (superuser, BYPASSRLS, a table or schema owner, or a member of one) or if an org-owned table is not forced. In development only, `db.rls.allowBypass: true` turns the role check into a warning.
- Compose: the Postgres container runs the same script on its first start (`scripts/db/initdb.sh`), with the passwords from `.env` (`compose.yaml`) or the dev-only ones (`compose.dev.yaml`).

## Queue (NATS)

The queue is off unless `queue.enabled` is true; `queue.driver` picks what carries it (`nats`, the only driver).
`nats.*` is only the connection, and Othra opens it only when a feature uses it. Othra connects as user `othra` in
its own account, `OTHRA`, as on the shared Altalune NATS ([altalune-id/nats](https://github.com/altalune-id/nats)).
Every app uses the same stream names, so the account is what keeps apps apart: never share one between apps.

```sh
OTHRA_QUEUE_ENABLED=true
OTHRA_NATS_URL=nats://<nats-service>.railway.internal:4222
OTHRA_NATS_USER=othra
OTHRA_NATS_PASSWORD=...   # the server's OTHRA_NATS_PASSWORD, at least 16 characters
```

The credentials may also go in the URL (`nats://othra:<password>@host:4222`). `nats.token` is for a NATS server
without accounts; set it or the user and password, not both. Deploy the server on private networking only, with a
volume at `/data` (see the shared server's README). Locally, `docker compose -f compose.dev.yaml up -d` runs NATS with the accounts in
`docker/nats/nats-server.conf` (`OTHRA` and `OTHER`, dev passwords of 16 characters or more). To run Othra on
the host against it: `OTHRA_NATS_URL=nats://localhost:4222`, `OTHRA_NATS_USER=othra` and
`OTHRA_NATS_PASSWORD=othra-dev-nats-password` (the dev compose default).

## File storage (S3)

Uploads are off unless `storage.driver` is set. With `storage.driver: s3`, the browser uploads straight to an
S3-compatible bucket with a presigned PUT; Othra never receives the file. `s3.*` is only the connection, and one
bucket can serve several Altalune apps (`storage.app` is the second key segment).

Cloudflare R2:

```sh
OTHRA_STORAGE_DRIVER=s3
OTHRA_STORAGE_PUBLIC_BASE_URL=https://files.altalune.id     # the bucket's custom domain
OTHRA_STORAGE_IMAGE_TRANSFORM=cloudflare                    # optional: resized images via /cdn-cgi/image/
OTHRA_S3_ENDPOINT=https://<account-id>.r2.cloudflarestorage.com
OTHRA_S3_REGION=auto
OTHRA_S3_BUCKET=altalune-files
OTHRA_S3_ACCESS_KEY_ID=...        # an R2 API token scoped to the bucket
OTHRA_S3_SECRET_ACCESS_KEY=...
```

- **CORS:** the bucket needs a rule for each console origin, with methods `PUT`, `GET`, `HEAD`, allowed header
  `content-type` and exposed header `etag`. Without it the browser's preflight fails and uploads never start.
- **Browser endpoint:** presigned URLs are signed for one exact host. Set `s3.browserEndpoint` only when browsers
  reach the S3 API on another host than Othra does (compose: Othra calls `http://garage:3900`, the browser
  `http://localhost:3900`). It must be exactly the host the browser uses, or every upload gets 403.
- **Public reads:** files are read from `storage.publicBaseURL`, never through Othra. On R2, attach the custom
  domain, disable the `r2.dev` URL, and add a WAF custom rule that blocks paths starting with `/private/` on that
  domain; private files are only ever read through short-lived signed URLs.

Locally, `docker compose -f compose.dev.yaml up -d` runs Garage (`dxflrs/garage`) and `garage-init`, which creates the bucket
`altalune-files`, a fixed dev key and the CORS rule for `http://localhost:${OTHRA_PORT:-5150}`. Public files are
served at `http://altalune-files.localhost:3902`. To run Othra on the host against it:

```sh
OTHRA_STORAGE_DRIVER=s3
OTHRA_STORAGE_PUBLIC_BASE_URL=http://altalune-files.localhost:3902
OTHRA_S3_ENDPOINT=http://localhost:3900
OTHRA_S3_REGION=garage
OTHRA_S3_BUCKET=altalune-files
OTHRA_S3_ACCESS_KEY_ID=GK000000000000000000000001
OTHRA_S3_SECRET_ACCESS_KEY=0000000000000000000000000000000000000000000000000000000000000001
```

## Signing keys

Every project signs its tokens with its own RS256 keys, sealed at rest with `secrets.encryptionKey`, which is
therefore required in every mode. A rotation publishes the new key first and makes it sign after
`keys.rotation.prePublish` (10 minutes); the old key stays published for `keys.rotation.overlap` (7 days). Project
editors rotate from the console or with `othra project keys rotate <project>`; `--now` makes the new key sign at
once, and verifiers that cached the old key set reject new tokens until they fetch it again.

Changing `secrets.encryptionKey` makes every sealed private key unreadable (the published public keys stay
servable). After a key change, run `othra project keys rotate <project> --now` for every project.

## Console sign-in and break-glass

Admins sign in at `/login` with a password (self-hosted, when `auth.password.enabled` is on) or with Continue with
Othra, which goes through the deployment's own `/p/system` issuer. Cloud has no passwords.

Locked out? Both commands need database access, like `othra serve`; with Compose, run them as
`docker compose exec othra /othra admin …`.

- `othra admin set-password --email <email> --password-stdin` sets a console password and signs out every session.
  It is refused when passwords are off.
- `othra admin sign-in-link <email>` prints a one-time sign-in link for an existing console account, or for the first
  owner an install with passwords off invited. It works once, for the magic-link TTL (15 minutes by default), and needs
  no email server. It needs `http.baseURL`. Treat it like a password.

Use one public URL (`http.baseURL`) per deployment. Every `othra serve` boot points the console's sign-in back at it, so
instances with different URLs would keep undoing each other. Operator commands never change it.

## Sign in to MCP with OAuth

With `mcp.enabled: true`, an MCP client given only `<http.baseURL>/mcp` signs a person in at Othra's console issuer, `/p/system`, and calls the admin tools as that person. API keys keep working on `/mcp`; `othra mcp` (stdio) needs neither. Basic auth mode has no console issuer, so MCP OAuth is off there.

```sh
OTHRA_MCP_ENABLED=true
OTHRA_MCP_CLIENT_HOSTS=claude.ai                     # hosts whose metadata document clients may sign in; empty keeps them out
OTHRA_MCP_AUDIENCE=https://othra.example.com/mcp     # optional; default <http.baseURL><http.basePath>/mcp
OTHRA_MCP_AUDIENCE_OVERRIDE=true                     # only when a proxy serves /mcp at another public URL
```

Othra registers its own `/mcp` resource server in the console project, at install and at every boot, from these keys; the console shows it read-only. The console project takes no registered clients, so an MCP client signs in through a Client ID Metadata Document (CIMD). Claude Code publishes one on `claude.ai`.

The client finds everything else itself: `/mcp` answers 401 with `WWW-Authenticate: Bearer resource_metadata="…"`, and `/.well-known/oauth-protected-resource<http.basePath>/mcp` names the issuer and the scopes.

Over stdio, `othra mcp` needs no key, no sign-in and no `mcp.enabled`. Run it with the same configuration as `serve`. It acts for one organization, the only one or the one `--org-id` names, with the read tools and `project_create`, and holds what an organization-wide API key may hold. It leaves out tools that send, call out, change trust, delete or return a secret. Give it only to an agent you trust like an organization admin.

What a token can do:

- it acts as the console account linked to that `/p/system` identity, so the person must have signed in to the console with **Continue with Othra** at least once; anyone else gets 401;
- it acts in the person's only organization and its first project; someone in several organizations reaches nothing;
- it holds the scopes the person granted, limited by their role there, and is never an operator;
- it can draft an invite (`member_invite`) and discard a draft, but never send one: a person sends it from the console;
- a tool whose scope the token was never granted answers 403 with `error="insufficient_scope"`, so the client asks for it; an outage answers 503 with `GEN009` and no challenge, so the client keeps its token.

Turning `mcp.enabled` off closes this sign-in at the next boot. An access token lives up to `oauth.accessTokenTTL`, so revoking a grant takes effect on `/mcp` when the current token expires. At startup Othra logs `boot: mcp oauth on` with the audience and the document's path.

## Verify a release

Releases are signed with keyless cosign by the release workflow of this repository.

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
