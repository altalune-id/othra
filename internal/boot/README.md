# boot

`boot` is the composition root. It turns `config.Config` into a running app:
it opens the database, builds every domain service, wires the surfaces onto
them and starts the workers. No other package wires domains together.

Keep this file in step with the code. When a domain, surface or worker is
added or removed, update the diagrams and the tables below in the same commit.

## Boot order

`Boot` (`boot.go`) runs these steps in order. Any error stops the boot.

```mermaid
flowchart TD
    PB["checkPublicBase: http.baseURL passes the web redirect rules"] --> A[setupTelemetry]
    A --> B["openDB: db.driver postgres opens the writer and the optional reader"]
    B --> C{db.autoMigrate?}
    C -- yes --> D[migrate]
    C -- no --> RG
    D --> RG["guardRLS: refuse a pool that row-level security would not hold"]
    RG --> E[kernel: log, pool, tracer, meter, reporter]
    E --> NA["buildNATS: opens NATS only when a feature selects it"]
    NA --> Q["buildQueue: queue.driver picks the driver, Disabled when queue.enabled is false"]
    Q --> RD["buildRedis: opens Redis only when a feature selects it"]
    RD --> S3["buildS3: opens the S3 bucket only when a feature selects it"]
    S3 --> ST["buildStorageDriver: storage.driver picks s3 or memory into Kernel.Storage, nil when unset"]
    ST --> F[buildServices: every domain service, the mail queue, file storage]
    F --> M[buildMailer: mail.driver picks mailer/console, mailer/smtp or mailer/resend]
    M --> R["buildLimiters: one limiter per rate limit group, Disabled unless switched on (memory or Redis store)"]
    R --> G[buildAuthSecrets: state secret, setup token]
    G --> H["firstBoot: basic system org / env genesis / log install URL, then reconcile the console client (serving boots only)"]
    H --> I[installRequired: is the install gate shut?]
    I --> CR["buildConsoleRP: the console relying party over the in-process issuer mux"]
    CR --> J["build surfaces: API, console, MCP, issuer routes (fill that mux), web routes (take the RP)"]
    J --> K[supervisor: register workers]
    K --> L[App]
```

`App.Run` starts the supervisor (`serve`). `App.RunMCP` serves the stdio allowlist
over stdio instead (`othra mcp`, `mcp_stdio.go`), with console mail sent to stderr. `App.SetPassword` (`othra admin set-password`), `App.SignInLink` (`othra admin sign-in-link`) and
`App.AddMember` (`othra member add`) are operator actions, booted with the
install URL, scheduler and consumer off.
`BootRemote` (`remote.go`) is the CLI side: config, a logger and a Connect
client (`internal/apiclient`) to a running server, with no database.

## Request flow

Each surface goes through its own chain, then reaches the same domain
service. Every service writes through its own store.

```mermaid
flowchart TD
    CLI["othra CLI"] -- Connect client --> API
    CLI -- "auth login / logout" --> WEB
    API["/api"] --> G1[InstallGate] --> C1[CrossOrigin] --> B1["BasicChallenge (basic mode)"] --> I1["RequestID, OTel, Wrap"] --> I2["authn + permission"] --> I3[tenantFromPrincipal] --> V1["validate (proto rules)"] --> DC
    WEB["web routes"] --> G2[InstallGate] --> C2[CrossOrigin] --> S2[Session] --> W2[WelcomeGate] --> DW
    CON["/console"] --> G3[InstallGate] --> S3[Session] --> W3[WelcomeGate] --> CG3["ConsoleGate: /login redirect or Basic challenge"] --> SPA[console SPA]
    SPA -. calls .-> API
    MCPH["/mcp HTTP"] --> G4[InstallGate] --> A4["mcp.Authenticate: key, /p/system token or Basic, no cookie; tenant from the Principal"] --> T4["tool scope check"] --> V4["validate (proto rules)"] --> DC
    MCPS["othra mcp stdio"] --> SYS["session.System(org) Principal, stdioTools() allowlist"] --> T4
    ACC["/p/{handle}/api/ (account.v1)"] --> H5["hosted group: no-store, CSP, CrossOrigin"] --> C5["CrossOriginProtection, POST JSON or proto only"] --> R5["hosted.Web.EndUser: issuer, active account, terms; tenant"] --> I5["RequestID, Wrap, end-user gate (EndUserTable)"] --> V5["validate (proto rules)"] --> DC
    LB["/healthz, /readyz"] --> HW["health web.go (no gate, session or CSRF)"] --> HS["health service.go"] --> DBH["db-health monitor"]
    HS -. "when Redis is used" .-> RDH["redis-health monitor"]
    HS -. "when NATS is used" .-> NAH["nats-health monitor"]

    DC["domain controlplane.go"] --> SVC["domain service.go"]
    DW["domain web.go"] --> SVC
    SVC --> ST["domain store.go, pg*.go"] --> PG[(Postgres)]
```

- **Public ids:** every id on a surface (Connect, MCP, CLI, console calls, `/login`'s JSON, webhook bodies and headers) is the 21-character `public_id`; UUIDs never leave the server and slugs appear only in URL paths. Each `controlplane.go` turns an incoming public id into its id once, through the `publicIDs` adapter (`publicids.go`, passed as `controlplane.Services.Refs` and to the MCP tools), and maps every outgoing id back. A malformed or UUID-shaped id is refused by the request rules (`GEN004`, `invalid_format`) before any lookup; an unknown or another org's well-formed id answers the same not-found. Members are named by the user's public id; API keys have none and are named by their hint within the org. `publicid_integration_test.go` fails if any RPC answers with a UUID.
- **Reach:** after the permission check, each `controlplane.go` checks that the caller reaches the org, project or resource (`kernel/authz.Reach*`). Out of reach answers 404.
- **MCP:** tools are generated from the same Connect services, so MCP and `/api` share one handler per RPC.
- **Request validation:** requests are validated against their proto rules (`buf.validate`, shared rules in `api/othra/v1/rules.proto`) before handlers run, on `/api` and MCP. `Boot` builds one `controlplane.Validator` (`Services.Validator`); the `/api` interceptor runs it after authn, the permission check and the tenant, and every generated MCP tool runs it right after decoding its input. A refusal is `GEN004` with the first field in `meta` and every field in `violations` (field, reason, param), never the value. The rules check shape only; services still enforce every domain rule. Slugs (`othra.slug`) and the new password's length repeat the domain's limits so clients see them first; the domain still checks them, plus reserved slugs, uniqueness and the rest of the password policy. A permission check that depends on the request itself (the key kind on `CreateAPIKey`, org-wide webhook events, membership of the org a request names) runs in the handler, after validation, so a caller who lacks it and sends a malformed request sees which fields are malformed (the public request shape, no data) before the 403.
- **MCP behind a same-host proxy:** the MCP SDK refuses, as DNS rebinding, a request on a loopback address whose `Host` is not loopback; `buildMCPServer` allows `http.baseURL`'s host there too (`mcp.WithAllowedHosts`, `mcpPublicHost`), so Caddy or nginx on the same host can proxy `/mcp` to `127.0.0.1` with the public `Host`. Every other public `Host` on a loopback connection still gets 403.
- **Credentials required:** `requireCredentials` (`http.go`) makes `/api` and `/mcp` answer 401 and the console redirect to `/login?return_to=…` (local) or send a Basic challenge (basic mode) when no credential is sent. `/login`, `/logout`, `/forgot-password`, `/reset-password`, `/install`, `/invite`, `/welcome`, `/terms`, `/privacy`, `/static`, `/healthz`, `/readyz` and the RFC 9728 document stay open. A request with no Principal reaches nothing (`kernel/authz`).
- **Security headers:** every response except `/mcp` gets `X-Frame-Options: DENY`, `Content-Security-Policy: frame-ancestors 'none'`, `X-Content-Type-Options: nosniff` and `Referrer-Policy: strict-origin-when-cross-origin` (`web.NewServer`, `middleware.SecurityHeaders`); a handler may override one (token pages send `no-referrer`, the API docs page its own CSP). The hosted pages under `/p/` replace the CSP with a strict one (`middleware.HostedCSP`): `default-src 'self'`, `img-src 'self' data:` (daisyUI's CSS texture) plus the origin of `storage.publicBaseURL` when storage is on (project logos), `style-src 'self'` plus a per-response nonce for the brand colours, `form-action 'self'`, `base-uri 'none'`, `object-src 'none'` and `frame-ancestors 'none'`. `/mcp` is left alone because MCP hosts frame its views. HSTS is not set by othra: set it at the TLS edge (Cloudflare, nginx).
- **No caching of pre-sign-in pages:** every response from the server-rendered routes (login, reset, invite, install, legal and any unknown path) carries `Cache-Control: no-store` (`middleware.NoStore`), so a browser never replays a token page or its verdict; `/static` and the console keep their own cache headers.
- **Unknown pages:** a path no server-rendered route claims gets the branded `layout.Error` not-found page with a link to the console (`ServerOpts.NotFound`, `notFoundPage` in `http.go`). Only the routes mux's own 404 is replaced, so a wrong method on a real route keeps its 405 and `Allow` header. `GET {basePath}/favicon.ico` answers 302 to `{basePath}/static/favicon.ico`.
- **Issuer routes:** `buildIssuerRoutes` (`http.go`) mounts `internal/oauth/oidc` for every project. `{basePath}/p/{handle}/oauth2/jwks.json`, `{basePath}/p/{handle}/.well-known/openid-configuration`, the host-root `/.well-known/oauth-authorization-server{basePath}/p/{handle}` (RFC 8414 path insertion), `/oauth2/token` and `/oauth2/userinfo` are `ServerOpts.PublicRoutes`: mounted on the outer mux with no session, CSRF check or `NoStore`. The documents sit behind `middleware.PublicCORS` with `Cache-Control: public, max-age=300` and a strong `ETag`; token and userinfo sit behind `middleware.BearerCORS` (any origin, GET and POST, `Authorization`, never credentials), answer `Cache-Control: no-store` and `Pragma: no-cache`, and are exempt from `CrossOriginProtection` (`oidc.CrossSitePOSTs`, beside `hosted.CrossSitePOSTs`) because they carry no cookie. A handle resolves through `Services.IssuerResolver` (`oidc.Resolver`, built in `buildServices`), which the documents and the hosted pages share: `project.Service.ResolveIssuer`, then `keys.Service.JWKS` under the project's scope. Each issuer is cached for 30 s and dropped on every key change (`keys.WithOnChange`) and every issuer handle change (`project.WithOnIssuerChange`). Cache misses are rate limited per client IP on `Services.AuthLimiter` (rule `issuer-lookup-ip`), failing open. An unknown, reserved or malformed handle answers one identical `404 {"error":"not_found"}`.
- **Hosted pages:** the end-user pages under `{basePath}/p/` are `ServerOpts.HostedPages`, their own group on the outer mux (`web.hostedHandler`). They get `no-store`, `Referrer-Policy: no-referrer`, a per-request `style-src` nonce, the cross-origin check and the `i18n` locale, plus the security headers every page has. They never get the admin `Session`, `SessionGate` or `WelcomeGate`: an admin cookie on `/p/<handle>/…` is ignored, and `hosted_integration_test.go` proves an admin who owes Othra's terms is not sent to `/welcome`. `ServerOpts.HostedGate` wraps only this group. The sign-in, authorize and end-session pages (`buildHosted`, below) live here. `/p/<handle>/account/…` is the end-user portal (`ui/portal`, embedded by `internal/web/portal`): after the active-session and terms checks, `hosted.Web` serves the portal's `index.html` for every path under it through its `hosted.Portal` port with that project's base path, API path, brand and sign-out token filled in per request (`layout.PortalValues`). Boot plugs in `portal.Page`, which answers `Cache-Control: no-store` and widens the CSP with a `script-src` nonce for the app's two inline scripts (`middleware.AllowNonceScripts`).
- **Account plane:** `account.v1`, the portal's API, is `controlplane.AccountPlane` at `{basePath}/p/{handle}/api/`, mounted by `buildIssuerRoutes` as one more hosted registrar beside `buildHosted` (`account.go`). It is never on `/api` and never an MCP tool. Its caller is a `session.EndUser`, not a `session.Principal`: `hosted.Web.EndUser` resolves the issuer of the path, this browser's active account with a live user session (else `ACC001`) and the project's terms (else `ACC010`), and mints the hosted `signout` and `federation` form tokens the portal posts. It answers an unknown handle (404) or a limited issuer lookup (429) itself. The plane accepts only `POST` with `application/json` or `application/proto` (no Connect GET), behind `http.CrossOriginProtection`, with `Cache-Control: no-store`; its interceptors are the shared `RequestID`, `Wrap` and `Validator`, plus a gate that refuses any procedure missing from `permission.EndUserTable()` (deny by default) and any call without an end user. The service is composed of one slice per domain (`enduser`, `federation`, `consent`, `pat` `controlplane.go`, as `controlplane.AccountSlices`); every handler takes the end user from the context and only `public_id`s of that end user's own rows from the request, and a foreign or unknown id answers the same not-found. The admin view of a project's end users (`enduser.v1`, `controlplane.EndUserService`, `end_user:read`/`end_user:revoke`, also MCP tools) reuses the same slices and services under the usual `/api` chain and project reach.
- **Embedded assets:** the console (`/console`, `internal/web/console`), the portal's build files (`/portal/`, `internal/web/portal`, outside `/p/` so they keep their cache headers) and the sign-in assets (`/static`, `internal/web/static.go`) are served from memory by `internal/web/assets`. Every file has a strong `ETag` (a hash of its bytes, computed once at startup) and `If-None-Match` answers `304`. Console files under `_nuxt/` have hashed names and get `Cache-Control: public, max-age=31536000, immutable`, except the build manifest `_nuxt/builds/latest.json` (`no-cache`); other console files get `public, max-age=3600`. Templ pages link `/static` files with `?v=<content hash>` (`web.StaticVersion`, passed to every page kit as `Kit.Version`); a matching version gets `public, max-age=31536000, immutable`, any other `/static` request `no-cache`. `index.html`, also served for every client route, is rebased once per handler by `internal/web/spa` (base path, `apiUrl`, `appVersion`; the portal's asset path), sent `no-cache` with the `ETag` of the rebased bytes, and gzipped in memory once. `make ui` writes `.br` and `.gz` next to each text asset (`ui/scripts/compress.mts`); a request whose `Accept-Encoding` allows it gets brotli, else gzip, with `Vary: Accept-Encoding` and an `ETag` per encoding. A `Range` request or a client without `Accept-Encoding` gets the plain file, a `.br` or `.gz` name answers 404, and a directory falls back to `index.html` (console) or 404 (`/static`).
- **Permissions:** `internal/permission` is the one table of the permissions each admin RPC needs; `EndUserTable()` is the end-user plane's own (`Self`, or `SelfRecent` for token creation), and no procedure is in both (all of them; a missing or empty entry is denied). `authz.AnyAuthenticated` admits any signed-in caller; `authz.PersonOnly` admits only a signed-in person (profile, password, sign out everywhere, leave org), so a key is refused before its request is validated; `authz.StaffOnly` admits only a person signed in on the web who is staff on this request (every `AdminService` call), else `SUP004`. The `holder` field in `scope/scopes.json` says who may hold a scope (left out: any credential; `person`: never a key; `console`: only a web session), and `authz.Admits` and `authz.Allowed` check it through `scope.Holds` before the operator flag. The `/api` interceptor reads it, and every generated MCP tool takes its RPC's entry (`permission.For` in `mcp.go`).
- **App-only tools:** a tool marked `app_only` carries `_meta.ui.visibility: ["app"]`, so a host that honours MCP Apps offers it to the MCP view, not the model; with `mcp.appsUI` off it is not registered at all. A drafted invite is sent only through one (`member_invite_confirm`) or the console; on a host that ignores the visibility the model can call it too.
- **MCP scopes:** `tools/list` and `tools/call` both check every one of the tool's permissions against those the caller holds (`mcpinternal.ScopesFromContext`). No Principal holds none.
- **MCP sign-in (OAuth):** with `mcp.enabled`, an issuer and no basic mode (`mcpOAuth`), `/mcp` also takes access tokens from `/p/system` (`Services.MCPTokens`, `auth.TokenAuthenticator` in `mcpChain`). The verifier reads the issuer's keys in process through `oidc.InProcess`, as the console RP does, and is pinned to `mcp.audience` (default `<base>/mcp`, RFC 8707). A token finds its person only through the console's `ConsoleIssuer` link (`Auth.Token`); in each of the person's orgs it holds its scopes ∩ their role there ∩ `scope.Holds` (`Principal.Orgs`), never as an operator; its default org is the first membership and that org's first project, and someone in no org reaches nothing. The gate (`tools/list`, the tool scope check) admits a permission any of those orgs grants (`authz.Admits`). `tools/call` puts the tool's permissions on `ctx` (`mcp.WithCallContext(authz.WithRequired)`), so a reach check admits an org only when that org's grant covers them, and a handler's `authz.Allowed(ctx, …)` reads the grant of the org it scoped to. `mcpSystemResource` is the one source of Othra's own resource server: install seeds it (`seedConsoleProject`) and every serving boot runs `reconcileMCPResource`, with `mcp.clientHosts` as its CIMD admission; with MCP OAuth off it closes that admission (`CloseSystem`), so `/p/system` stops advertising CIMD. Othra serves that server's RFC 9728 document itself, so `resourceserver.ReconcileSystem` marks it trusted and verified without a fetch, the scheduled re-check skips it, and no RPC changes it (`PRJ011`). The document is mounted at the root, outside `http.basePath` and the session and CSRF gates. Answers: no credential 401 with `resource_metadata`; a refused credential `invalid_token`; a tool scope never granted 403 `insufficient_scope`; an outage 503 `GEN009` with no challenge.
- **stdio:** `othra mcp` runs as `session.System(org)`, never as "no Principal": pinned to one org (`--org-id`, else the only org), holding what an org-wide key may hold (`authz` maps the system source to `scope.HolderAny`), never an operator. The pin also sets the tenant scope, so project lookups answer under row-level security. It serves the `stdioTools()` allowlist and needs no `mcp.enabled`. A stored session naming the system source never loads (`session.SystemSessionError`).
- **Who calls services directly:** any signed-in surface (Connect, MCP, a signed-in web page) calls the `controlplane` handlers, never a service, because the handlers hold the permission and reach checks; services check domain rules only. Only pre-sign-in pages (login, install, invite landing), operator commands that boot the `App`, and workers call services directly. `reach_integration_test.go` calls every RPC from another org, and with a key limited to another project of the same org (only `GetOrg`, `ListOrgs` and `ListProjects` answer; the list holds only what the key reaches).

## Domains and their surfaces

| Domain           | Service deps (ports)                                                                                                                                                                                                                                                                                                                                                                                                   | Connect + CLI                                                                                                                                                                                                                                                     | MCP tools                                                                                                                                                | Web routes                                                                                                                                                                         |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `org`            | member (a person's role and permissions in each org, on ListOrgs)                                                                                                                                                                                                                                                                                                                                                      | ✓                                                                                                                                                                                                                                                                 | ✓                                                                                                                                                        | —                                                                                                                                                                                  |
| `org/invite`     | member (actor, add from invite), user (create, by email, accept terms), org (name, slug), user (contact, public id), mail queue, webhook (`invite.created`, `member.added` to every project's subscribers, in the same transaction); auth (sign-in, sessions, the auth rate limiter) on the web side; auth lists and accepts a person's own invites through `myInvites`; org (public id → id, `publicIDs`) for the API | ✓ (writes: people and the operator only); CLI `invite create/list/resend/revoke`                                                                                                                                                                                  | `member_invite` (drafts only); `member_invite_confirm`, `member_invite_discard` (app-only)                                                               | `/invite/{token}`, `/invite`, `POST /invite/join`, `/invite/accept`, `/invite/switch` (local login only)                                                                           |
| `org/member`     | effects: sessions, apikey (personal keys), user (contact), org (name), mail queue                                                                                                                                                                                                                                                                                                                                      | ✓ (role changes and removal: people and the operator only; leave: the signed-in person); CLI `member add` (operator, boots the `App`)                                                                                                                             | `member_list`                                                                                                                                            | —                                                                                                                                                                                  |
| `org/role`       | limits (`org.custom_roles`), audit, system org (`systemOrgID`, refused in the cloud system org), member (actors: the permissions a person holds, `PermissionsIn`); member reads it back through `customRoles` for `PermissionsOf`; public ids through `publicIDs.RoleID` (`resolve_role_by_public_id`)                                                                                                                 | ✓ `RoleService` (list `member:read`; create, update, delete `role:write`, owner-only by default; people and the operator only)                                                                                                                                    | —                                                                                                                                                        | —                                                                                                                                                                                  |
| `project`        | org (the org slug its default issuer handle is built from); the public base URL for issuer URLs; storage (the logo purpose: signed uploads, verify, sweep); member (a person lists the projects of every org they belong to); upstream and federation (the email-link guard, PRJ010)                                                                                                                                   | ✓                                                                                                                                                                                                                                                                 | ✓                                                                                                                                                        | —                                                                                                                                                                                  |
| `keys`           | project (the after-create hook generates each project's first key in the project's unit of work), sealer (private keys sealed with AAD `signing_key:<project_id>:<kid>`); boot projects (promote/prune per org and project)                                                                                                                                                                                            | ✓ `ListSigningKeys` (`project:read`), `RotateSigningKey` (`project:write`, the whole project); CLI `project keys list/rotate <project> [--now]`                                                                                                                   | `signing_key_list`, `signing_key_rotate`                                                                                                                 | —                                                                                                                                                                                  |
| `client`         | project (`project.Service.LockIssuerHandle`: the first client locks the issuer handle in its unit of work), `internal/oauth/redirecturi` (redirect URI rules); the `kernel/usage` batcher (`last_used_at`, recorded by `oidc` on each token issue)                                                                                                                                                                     | ✓ ListClients/GetClient (`project:read`), Create/Update/DeleteClient (`project:write`, the whole project), Generate/Rotate/RevokeClientSecret (`project:write`, a signed-in person only, `CLT005`)                                                                | `client_list`, `_get`, `_create`, `_update`, `_delete` (no secret tool; `client_create` never returns a secret)                                          | —                                                                                                                                                                                  |
| `resourceserver` | project (issuer URL; the first server locks the issuer handle in its unit of work), client (names and ids of linked clients), user (the public id a trust log line names), the RFC 9728 verifier (`httpclient`, no redirects); boot projects (re-check per org and project)                                                                                                                                            | ✓ List/Get (`project:read`), Create/Update/Delete/Verify (`project:write`, the whole project), `SetResourceServerTrust` (`project:write`, a signed-in person, self-hosted only), ListLinks (`project:read`), LinkClient/UpdateLink/UnlinkClient (`project:write`) | `resource_server_list`, `_get`, `_create`, `_update`, `_delete`, `_verify`, `resource_server_link_list`, `_create`, `_update`, `_delete` (no trust tool) | —                                                                                                                                                                                  |
| `enduser`        | mail queue (the sign-in email, enqueued in the link's unit of work); boot projects (prune per org and project)                                                                                                                                                                                                                                                                                                         | — (hosted pages under `/p/<handle>/` only)                                                                                                                                                                                                                        | —                                                                                                                                                        | —                                                                                                                                                                                  |
| `consent`        | — (boot hands it the client service hook that drops a changed CIMD client's consents)                                                                                                                                                                                                                                                                                                                                  | — (hosted `/consent` only)                                                                                                                                                                                                                                        | —                                                                                                                                                        | —                                                                                                                                                                                  |
| `upstream`       | sealer (the client secret, AAD `upstream_provider:<project_id>:<id>:client_secret`), project (the sign-in guard locks the project row; the issuer URL its redirect URI is built from)                                                                                                                                                                                                                                  | Connect only (the secret is write-only; create and update need a person)                                                                                                                                                                                          | ✓                                                                                                                                                        | —                                                                                                                                                                                  |
| `federation`     | upstream (credentials, enabled), enduser (find by email, create, sign in), the upstream IdP (`oidcrp`, `httpclient`, no redirects)                                                                                                                                                                                                                                                                                     | — (hosted pages under `/p/<handle>/federation/` only)                                                                                                                                                                                                             | —                                                                                                                                                        | —                                                                                                                                                                                  |
| `pat`            | resourceserver (servers that take personal tokens, their scopes), enduser (the `sub`), the `kernel/usage` batcher (`last_used_at`); boot projects (prune per org and project)                                                                                                                                                                                                                                          | account.v1 token RPCs (the signed-in end user)                                                                                                                                                                                                                    | —                                                                                                                                                        | `/oauth2/introspect` (through `oidc`)                                                                                                                                              |
| `apikey`         | project (ids), member (the creator's current permissions cap every key: a personal key by its owner's, an org or project key by its creator's, and by the admin set without `member:write`, `apikey:write` and `role:write` when it has no creator; a key whose creator left the org is refused with 401, one whose creator is suspended with `AUT008`)                                                                | ✓                                                                                                                                                                                                                                                                 | —                                                                                                                                                        | —                                                                                                                                                                                  |
| `webhook`        | project + org (refs), project (org of project), outbox                                                                                                                                                                                                                                                                                                                                                                 | ✓ (org events `invite.created`, `member.added`: only a caller who reaches the whole org and holds `member:read` subscribes or reads their payloads)                                                                                                               | ✓                                                                                                                                                        | —                                                                                                                                                                                  |
| `user`           | —                                                                                                                                                                                                                                                                                                                                                                                                                      | CLI `admin set-password` (operator, boots the `App`)                                                                                                                                                                                                              | —                                                                                                                                                        | —                                                                                                                                                                                  |
| `admin`          | limits (`kernel/limits`), audit (system org, `systemOrgID`), public ids (`adminRefs`: org, user, project both ways); support: sessions, auth (ends a visit), member, org, mail queue; portal: the admin definers, project, user, member (staff, owners), auth (`RevokeAccess`, on suspend), audit                                                                                                                      | ✓ `AdminService` (staff only); CLI `admin limits list/set/unset` (operator, boots the `App`, as the system actor)                                                                                                                                                 | —                                                                                                                                                        | —                                                                                                                                                                                  |
| `auth`           | user, member, org, project, sessions, passwords; password resets (its own store, user, sessions, mail queue); the auth rate limiter on the web side; enduser (`systemSessions`: sign out everywhere also ends the person's `/p/system` sessions); invites (`myInvites`: only for the email this console sign-in verified)                                                                                              | whoami; `UpdateProfile`, `ChangePassword`, `SignOutEverywhere`, `SetActiveOrg`, `CreateOwnOrg`, `ListMyInvites`, `AcceptMyInvite` (people only; not MCP tools); CLI `auth login/logout/whoami` (profiles through `CLIProfiles`)                                   | `auth_whoami`                                                                                                                                            | `/login` (`POST` only with passwords on), `GET /login/oidc`, `GET /oauth/callback`, `/logout`, `/forgot-password`, `/reset-password/{token}`, `/reset-password` (local login only) |
| `install`        | user (create, accept terms), org, member, project (default + console), client (the console client), invite (the owner invite when passwords are off); auth (sign-in); upstream (seeds the console project once)                                                                                                                                                                                                        | —                                                                                                                                                                                                                                                                 | —                                                                                                                                                        | `/install` (terms and privacy consent, `layout.Consent`) + `InstallGate`                                                                                                           |
| `legal`          | user (accept terms), auth (rotate session); its own store (document snapshots, acceptance history)                                                                                                                                                                                                                                                                                                                     | —                                                                                                                                                                                                                                                                 | —                                                                                                                                                        | `/terms`, `/privacy`, `/welcome` + `WelcomeGate` (asks again when the terms changed after the person accepted them)                                                                |
| `health`         | readiness checks (db-health monitor; redis-health and nats-health monitors when Redis or NATS is used)                                                                                                                                                                                                                                                                                                                 | —                                                                                                                                                                                                                                                                 | —                                                                                                                                                        | `/healthz`, `/readyz` (probes slot, root-anchored)                                                                                                                                 |

Every domain follows the same file layout: `<domain>.go`, `errors.go`,
`ports.go`, `store.go` + `pg*.go`, `service.go`, then one file per surface
(`controlplane.go`, `cli.go`, `web.go`), with templ in `<domain>/views`.

`internal/cli` is only the CLI shell: the root command, flags, config, and the
URL, token, profile and session-file resolution. Each domain's command tree is
its `cli.go` (`NewCmd`). Domains never import `internal/cli`, `internal/boot`,
`internal/controlplane` or `internal/web` (only `internal/web/layout`); the CLI's
Connect client lives in `internal/apiclient`, which imports no domain.

## Service wiring

`buildServices` (`services.go`) builds each service once and passes it to
whoever needs it. An arrow means "depends on". Small adapters in `services.go`
(`projectIDs`, `projectOrgs`, `ownerRoles`, `refResolver`, `memberPeople`, `memberDirectory`,
`memberOrgs`, `systemOrgID`) fit one service to another domain's port; `memberPeople` and `memberOrgs`
(name and slug) serve `invite` too. `publicIDs` (`publicids.go`) turns org, project, user and
resource (webhook endpoint) public ids into ids and back for every surface handler.
A collaborator a service needs is a constructor argument with no nil fallback: leaving it out fails to compile, and a nil
one fails the first call that needs it rather than switching the feature off. Only the org and project after-create hooks
and install's seed may be nil (nothing more runs), and legal's store only with its users, for the read-only pages served
before a database exists. Setters remain only for optional settings with a working zero value (logger, clock, limits,
feature flags) and the audit writer (`WithAuditor`, always set in `buildServices`), for cache-invalidation hooks where nil means no listener, and for the edges that close a cycle. A cycle
edge fails closed when unset, never skipping its work: `project.WithOrgSlugs` (org needs project; creating a project fails),
`project.WithSignInMethods` (upstream and federation need project; turning the email link off is refused),
`member.WithEffects`, `member.WithDirectory` and `member.WithInvites` (apikey, org and invite need member; a removal,
demotion or leave, or an add by email, fails and rolls back), `client.WithLinks` (resourceserver needs client; `Admit` fails) and
`client.WithOnMetadataChange` (consent needs grant, which needs client; a changed metadata document fails to refresh).

```mermaid
flowchart TD
    subgraph Flows["sign-in flows"]
        install
        legal
        auth
        invite
    end
    subgraph Ops
        health
    end
    subgraph Resources
        webhook
        apikey
        keyAuthn["apikey.Authenticator"]
        resourceserver
        client
        enduser
        federation
        grant
        pat
    end
    subgraph Core
        org
        project
        member
        role
        user
        sessions[(session store)]
        mailqueue[(mail queue)]
    end

    install --> auth
    legal --> auth
    install --> user & org & member & project & legal
    legal --> user
    invite --> member & user & org & mailqueue & webhook & legal
    invite -. web .-> auth & sessions
    auth --> user & member & org & project & sessions & mailqueue

    webhook --> project & org
    apikey --> project & member
    keyAuthn --> member
    resourceserver --> project & client
    client --> project
    enduser --> mailqueue
    federation --> enduser
    tokens["oidc token, userinfo"] --> client & grant & enduser & keys
    introspect["oidc introspect"] --> resourceserver & pat & grant & client & enduser
    pat --> resourceserver & enduser
    member -. effects .-> sessions & apikey & user & org & mailqueue
    member --> role
    role -. actors .-> member
    health --> dbh[(db-health monitor)]

    org --> project
```

**Unit of work:** a use case owns its transaction; stores never begin one. `buildServices` makes one
`db.NewTransactor(k.Pool)` and hands it to every service that writes more than one row (`org`,
`org/member`, `org/role`, `org/invite`, `install`, `legal`, `resourceserver`, `client`, `enduser`, `federation`, `grant`, `pat`, the password resets in `auth`). A store joins the transaction on `ctx`
(`db.Read`, `db.Write`, `db.InTx`) or opens its own: `db.Read` a read-only one on the reader, the others one on the
writer. Every statement therefore runs in a transaction, and a nested `RunInTx` joins the outer one.

**Tenant scope:** the transaction that `kernel/db` opens starts with one
`set_config('app.current_org_id' | 'app.current_project_id' | 'app.current_user_id', …, true)` from `tenant.Peek(ctx)`
(an absent id is `''`). The settings are transaction-local, so they never outlive the transaction on a pooled
connection; nothing sets session state. Joining a unit of work scoped to one org from a context scoped to another fails
with `db.ErrTenantMismatch`; otherwise the outermost transaction's scope stays in force, except that the project follows the
joining context: each join sets `app.current_project_id` (`set_config(…, true)`) to the context's project, or clears it
when the context names none. `kernel/db`'s guard tests fail if any other package begins a transaction,
reads `pool.R`/`pool.W` (boot excepted: it hands `pool.W` to the session store and the health monitor) or sets session
state (`SET`, `RESET`, `set_config`; the migrator's `SET ROLE` excepted).

**Where the scope comes from:** `/api` sets it from the Principal (`tenantFromPrincipal`), and `/mcp` does the same in
`mcp.Authenticate`. Every service method that takes an org id starts with `tenant.WithOrg(ctx, orgID)`, so an operator
acting on another org reads that org's rows; `member.ListByUser` adds `tenant.WithUser`. Creating an org (and install's
system org) scopes to the new org's id before its transaction opens; an invite join or accept scopes to the invite's org.
Workers enumerate orgs through `list_org_ids()` and run each org scoped. Row level security on the org-owned tables
(`schema/README.md`) returns nothing to a query whose scope is missing.

`org → project` is the after-create hook that adds the default project, in the org's unit of work: if it fails, the org
is not created. The same hook makes the creator its owner (`ownNewOrg`): a person's `CreateOrg` or `CreateOwnOrg`
records them in `created_by`, while an operator's leaves it empty. Only cloud lets a person create an org, and it refuses an
API key's `CreateOrg`. `project → keys` is the
same for a project: `project.Create` opens its unit of work scoped to the new project's org only (never the caller's
active project), and the hook generates the project's first active signing key, narrowing that unit of work to the new
project; if the key fails, the project is not created.

**Limits:** `buildServices` makes one `limits.Service` (`kernel/limits`, `Services.Limits`; `limitsConfig` maps the mode
and `compliance.contactEmail`) and hands it to every service whose create a limit counts. Each check runs in the
create's unit of work: lock the subject rows (user, then org, then project), count, `Check`, insert. `org.Service.Create`
checks `user.orgs_created` (the `count_orgs_created_by` definer); staff, through `member.Service.IsStaff`
(`WithStaffLookup`), are exempt. Every membership insert in `member.Service` (`Add`, `AddExisting`, `AddFromInvite`, so
org create, invite accept and OIDC join) checks `user.orgs_joined` (the `list_memberships_of_user` definer, the system
org neither counted nor checked, staff exempt) and `org.members`; `systemOrgID` fits `org.Service.System` to
`member.SystemOrg`. A direct `AddExisting` (through `member.WithInvites`) and sending an invite (`invite.Service.Create`,
`ConfirmDraft`; not `Resend`) check `org.members` against members plus pending invites to other emails. `project.Service.Create` (the org's default project included)
checks `org.projects`; the console project is neither checked nor counted. A refusal is `LIM001`. Limits count console
users, orgs and projects only, never a project's end users.

**Audit:** `buildServices` makes one `audit.Writer` (`kernel/audit`, `Services.Audit`) and hands it to every service that
records an admin's change. Each change and its `audit_events` row commit in one unit of work; the writer refuses a call
with no unit of work and one for another org. A detail never holds a secret or a token.

| Recorded by                   | Actions                                                                                                                                                                                                 |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `org`                         | `org.updated`                                                                                                                                                                                           |
| `org/member`                  | `member.added`, `member.role_changed`, `member.removed`, `member.left`                                                                                                                                  |
| `org/invite`                  | `invite.sent`, `invite.resent`, `invite.revoked`                                                                                                                                                        |
| `org/role`                    | `role.created`, `role.updated`, `role.deleted`                                                                                                                                                          |
| `apikey`                      | `apikey.created`, `apikey.revoked`                                                                                                                                                                      |
| `client`                      | `client.created`, `client.updated`, `client.deleted`, `client.secret_created`, `client.secret_rotated`, `client.secret_revoked`                                                                         |
| `resourceserver`              | `resource_server.` + `created`, `updated`, `deleted`, `verified`, `trust_set`, `admission_set`, `personal_tokens_set`, `link_set`, `link_removed`, `secret_created`, `secret_rotated`, `secret_revoked` |
| `upstream`                    | `upstream.created`, `upstream.updated`, `upstream.enabled_set`, `upstream.deleted`                                                                                                                      |
| `keys`                        | `signing_key.rotated` (an admin's rotation; the scheduled promote and prune record nothing)                                                                                                             |
| `controlplane.EndUserService` | `end_user.session_revoked`, `end_user.app_disconnected`, `end_user.token_revoked`                                                                                                                       |
| `admin`                       | `limit.set`, `limit.cleared`, `user.suspended`, `user.unsuspended` (the system org), `support.entered` (the visited org)                                                                                |
| `auth`                        | `support.exited`                                                                                                                                                                                        |

`member → …` (dotted) are the effects set by `memberEffects` after every service exists
(`apikey` already depends on `member`). A removal ends the person's sessions, revokes their
personal keys in that org and queues a notice; a role change queues a notice and, when it lowers
the role, ends their sessions; leaving revokes their personal keys. All of it runs in the
membership change's transaction. Notice links start at `publicBase(cfg.HTTP)` (also used for
the install URL). A person follows their role in the orgs they belong to and holds nothing
elsewhere. No one acts on or grants more permissions than they hold, so only owners touch
owners. Basic auth and the CLI `App` keep full operator power; a person is never an operator,
and the stdio System principal is no operator.
`auth` gets `WithStaff(caps.Staff)` (on in cloud, off in selfhosted): a person holding the built-in
`owner` or `admin` role in the system org is staff (`member.IsStaff`, `Principal.Staff`), checked on every
refresh and never stored. Outside a support session staff are a normal member. `auth` also gets
`WithSupport(audit writer, publicIDs)` to record the end of a support session, and `Deps.Contact`
(`compliance.contactEmail`), named in the suspended refusal; the key authenticator gets the same contact.
**Support sessions (cloud):** `admin.Service.WithSupport` (sessions, `auth.Service` as the ender, member,
org, mail queue) opens a read-only visit to one org on the staff member's browser session: the session row
(`Principal.Support`, sealed in the payload), `support.entered` in the target org and one notice per owner
commit in one unit of work scoped to that org; an open visit to another org ends first in its own unit of
work (`support.exited`, cause `replaced`). `auth.Service.RefreshSession` (the session authenticator and the
console session middleware) applies a live visit (active org = target, first project, every read scope),
and when it expired or the person lost staff, it locks the session row (`LoadForUpdate`), writes
`support.exited` once as the stored staff user and stores the session without it. The `/api` tenant
interceptor, given the permission table, runs `@staff` calls unmarked, refuses `@authenticated` and
`@person` calls but `Whoami` with `SUP001`, and marks every other call `db.WithReadOnly`; the console
session middleware marks it too, except the POSTs to `/welcome`, `/logout` and `/invite/switch`. Signing out deletes the
session even when the visit cannot be ended. A permission a support principal lacks answers `SUP001`.
**Admin portal (cloud):** `admin.Service.WithPlatform` reads every org and user through the
`admin_list_orgs` and `admin_list_users` definers (`admin.NewDirectory`), an org's projects and owners under its
scope (`member`), platform activity from the system org, and suspends a person (`user.Service.Suspend`, then
`auth.Service.RevokeAccess`, `user.suspended` with the reason under the system org; staff cannot be suspended). `AdminService` serves it, every
procedure `@staff`. A suspended person is refused with `AUT008` at local and OIDC sign-in, on session
refresh, on a `/p/system` access token (`/mcp` answers 403, no challenge) and on every API key they created.
`RevokeAccess` ends their console sessions, their `/p/system` user sessions and every `/p/system` grant family, offline
access included, in the suspension's transaction; a `/p/system` personal token introspects as inactive while they are
suspended (`patSubjects`). A suspended person can still sign in at `/p/system`, but every surface of Othra refuses what
that sign-in issues. Suspension covers console users only: a project's end users are never matched, even by email.
`WithDirectory(memberDirectory{…})` lets `member add --org-id` find the user by email and the org by
its public id.
`auth.Service` also changes a person's own account for the console profile page: `ChangePassword` checks
the current password, sets the new one, ends every other session (the `/api` interceptor and the web
session middleware put the request's session id on `ctx`, `session.SIDFrom`) and queues a "your
password was changed" email, in one unit of work; `SignOutEverywhere` ends every session.
A person works in one org at a time: `SetActiveOrg` moves the session to another org they belong to
(`session.Store.Update` keeps the expiry; the next refresh keeps the choice while the membership
lasts) and answers not found for any other org.
`ListOrgs` lists every org a person belongs to, and the console switches before it opens one
(the `active-org` route middleware).
`auth.Resets` (`Services.Resets`) is password reset by email, wired only with local login. A request
answers the same for every email and queues a link only for a person with a password and no
unused link younger than two minutes (a new link replaces older unused ones); the link
(`/reset-password/{token}`, valid one hour, stored as a SHA-256) moves the reset's public id into a
signed cookie (`session.SignedCookie`) and leaves the URL. Setting the password is one unit of
work: the link is used by a conditional UPDATE, the password is set, every session of the person
ends and a "your password was changed" email is queued. The `WelcomeGate` skips `/forgot-password`
and `/reset-password`, so a token is never copied into `/welcome?return_to=…`.
`system.go` builds `Services.Install` (`buildInstall`, after the invite service). Install, in one unit of work, creates
or claims the system org and gives it two projects: `default` and the console project (`project.CreateSystem`, slug
`console`, issuer handle `system`, brand "Othra", keys through the project after-create hook), the upstream seed on the
console project, and its client (`client.CreateSystem`, `registration_kind = system`: public web, `none`, PKCE, implicit
consent, `authorization_code` only). The console client's redirect and sign-out URIs come from `consoleURIs`
(`<publicBase>/oauth/callback` and `<publicBase>/console/`); every serving boot's `firstBoot` puts them back with
`client.ReconcileSystem` under the client's row lock, so changing `http.baseURL` never locks admins out and two replicas
write once; an operator command's boot (no install URL) leaves them alone. `Boot` first checks `http.baseURL` against the web redirect rules (`checkPublicBase`) and refuses one they
reject, naming the key. `auth.password.enabled` (`config.PasswordsOn`, on in
selfhosted, off in cloud) chooses the first owner: a password account, or, when off, an owner invite with no inviter and no
email (`invite.InviteOwner`), which `install.Required` counts as installed. The system org (ORG007), the console project
(PRJ011: name, slug, handle, the email link off, and any new client or resource server in it) and the console client (CLT009,
links included) are read-only on every surface; branding, logo, terms URLs, upstream IdPs and key rotation stay editable.
`project.Service.IsSystem` is the one check the client and resource-server services ask.
**Console sign-in through `/p/system`.** `Boot` makes a private mux and first builds the console relying party over it
(`buildConsoleRP`, `consolerp.go`); `buildIssuerRoutes` then registers the issuer routes on that mux a second time, and
`buildRoutes` hands the RP to the console sign-in and the invite landing. It is an `oidcrp` client whose HTTP transport is
`oidc.InProcess` over that mux,
so discovery, the JWKS and `/token` answer exactly as they do for apps, with no request leaving the process. The transport
marks each request in its context; `/token` refuses the console client (`registration_kind = system`, no secret) without
that mark, and skips its IP limits for it. The client is resolved on first use, since it exists only after install, with
the issuer from the current public URL. `auth.Web.WithConsoleSignIn` adds `GET /login/oidc` (state, nonce and S256
verifier in a signed `HttpOnly` cookie on `/oauth/callback` for 10 minutes) and `GET /oauth/callback`, which hands the
validated ID token to `auth.Service.LoginOIDC`: the account linked to the `/p/system` subject (stored under the fixed
issuer `othra:system`, so a public-URL change keeps every link), else one unlinked account with that verified email,
linked once and never re-pointed (AUT007), else the invite the sign-in started from or the system org's email-only owner
seat, which creates a passwordless account and accepts the invite in one unit of work; in cloud any other verified email
gets an account with no org, elsewhere AUT005. With `auth.rememberLastUser` (default on) the callback keeps the verified
email in an `othra_last_user` cookie (90 days, a hint only); `/login` then offers "Continue as …" with that `login_hint`,
"Use another account" sends `prompt=select_account` and forgets it, and a start with no hint sends `prompt=select_account`
so `/p/system` never signs in silently to whichever session is live. Sign-out ends the console session, ends in process the `/p/system` grant
the ID token's `sid` names and its user session (`consoleRP.EndSystemSession`), then sends the browser to
its end-session with the ID token as the hint, or with `client_id` alone once the hint's key is no longer published, and
back to `/login` when `/p/system` names no end-session endpoint. `auth.Service` is built after the invite service for this. The invite
landing offers Continue with Othra (`/login/oidc?invite=…`) when the console RP exists, and its password form only with
`auth.password.enabled`. `othra admin sign-in-link <email>` (`App.SignInLink`) issues a `/p/system` magic link for an
existing console account, or for the system org's unclaimed email-only owner seat, skipping only the resend cooldown (the
email-link switch holds, as at redeem), prints it, and logs only its public id; it needs `http.baseURL` and returns to
`<basePath>/login/oidc`, the one console path `/p/system`'s hosted pages may hand off to.
`install → auth` and `legal → auth` exist only on the web side, wired in
`http.go`. `buildLegal` builds `Services.Legal`. With local login, `firstBoot` publishes the built-in
documents: each `updated` value is a version, stored once with its text in `legal_documents`
(a stored version whose text changed stops the boot). Every acceptance (install, join,
`/welcome`) appends a `terms_acceptances` row naming both versions, in the same transaction as
`users.terms_accepted_at`. The `WelcomeGate` asks again when a person accepted before the current
versions were first published. With `compliance.termsURL` or `compliance.privacyURL` set, nothing
is snapshotted and no history is kept (a known limit); the gate then uses
`compliance.termsUpdatedAt`, which may not be in the future. The built-in pages name `compliance.contactEmail`
wherever their text holds `%CONTACT%` and drop those lines when it is unset; `mode: cloud` refuses
to boot without it while either built-in page is served. `compliance.company` and
`compliance.contactEmail`, when set, appear under the built-in `/terms` and `/privacy` documents; the
hosted `/p/<handle>` pages use each project's own legal settings instead.

## Postgres

`db.driver` (`postgres`, the default and only driver) is the feature: the stores, the outbox, the
mail queue and the sessions keep their tables there. `postgres.*` is the connection.

- **Config:** `postgres.dsn` (secret, required), `postgres.role` (the role the DSN must log in as;
  `pg.Open` refuses any other `session_user` and never runs `SET ROLE`, which a transaction pooler would
  leak), `postgres.schema` (default `public`) and `postgres.tablePrefix` (both bootstrap: the
  stores and the templated migrations use them), the pool (`postgres.maxOpenConns`,
  `postgres.maxIdleConns`, `postgres.connMaxLifetime`, `postgres.connMaxIdleTime`), the connect
  retry (`postgres.connectTimeout` 5s, `postgres.connectBackoff` 250ms), `postgres.reader.*` (a
  replica; empty `postgres.reader.dsn` reads from the writer), `postgres.migrator.{dsn,role}` (the
  credential migrations run on; empty uses `postgres.dsn`) and `postgres.health.{interval,timeout}`
  (30s, 2s). `db.autoMigrate` (default true) migrates at start. `db.rls.allowBypass` (default false,
  bootstrap) lets a role that bypasses row-level security boot with a WARN; config refuses it when
  `env` is production or `mode` is cloud. Env: `OTHRA_POSTGRES_DSN`, `OTHRA_POSTGRES_MIGRATOR_DSN`,
  `OTHRA_DB_DRIVER`, `OTHRA_DB_AUTO_MIGRATE`, `OTHRA_DB_RLS_ALLOW_BYPASS`, …
- **Connection:** the root package `pg` (`pg.Open`) opens a `*sql.DB`, retries the ping with backoff
  within `postgres.connectTimeout`, checks the login role, and applies the pool. No error or log carries
  a password. `db.go` here maps `postgres.*` to one `pg.Config` for the writer and one for the
  reader, and builds `db.Pool{W, R}`; the reader aliases the writer when it has no DSN.
- **Migrations:** `migrate` opens `postgres.migrator.dsn` (or `postgres.dsn`) with
  `postgres.migrator.role` and runs every migration under the advisory lock
  `migrate:<postgres.tablePrefix>` (`pg.RunWithAdvisoryLock`), so concurrent instances migrate once.
- **RLS guard:** after migrating, `guardRLS` (`db.go`) probes the writer and a distinct reader
  (`pg.ProbeRLS`, catalog only) and `db.CheckRLS` refuses to start when:
  1. `session_user` or `current_user` is, or is a member of (any path), a superuser, a BYPASSRLS role,
     the schema owner or a table owner (only this one relaxes, to a WARN, under `db.rls.allowBypass`);
  2. a table with `org_id` (or `orgs`) lacks `ENABLE`, `FORCE`, a policy that reads the tenant scope,
     write coverage, or has a policy that does not read it;
  3. a `SECURITY DEFINER` function is not owned by the schema owner or PUBLIC may execute it;
  4. `row_security` is off.

  The error names each reason and its fix. Tables come from the catalog, so a new org-owned table
  that forgets its policy is refused without any list to update.

- **Shutdown and readiness:** the kernel closes the pool on shutdown. The `db-health` worker
  (`pg.HealthMonitor`) pings the writer and a distinct reader once at start; after that it pings only
  when `/readyz` asks and the last result is older than `postgres.health.interval`. While one does
  not answer, `/readyz` answers 503.

## Redis

Othra has one Redis connection, `redis.*`, and opens it **only when a feature selects it**. Each
feature picks its driver in its own block; today only `rateLimit.driver: redis` does (with a rate
limit group on). With the default config Othra never connects to Redis; a `redis.url` that no
feature uses is ignored with one INFO line.

- **Config:** `redis.url` (secret; `redis://[user:password@]host:port[/db]`, or `rediss://` for
  TLS), `redis.keyPrefix` (default `othra:`), `redis.maxConnections` (10),
  `redis.minIdleConnections` (0), `redis.maxIdleTime` (5m), `redis.connectTimeout` (5s),
  `redis.readTimeout` (3s), `redis.writeTimeout` (3s). Env: `OTHRA_REDIS_URL`,
  `OTHRA_REDIS_KEY_PREFIX`, … A feature on `redis` with no `redis.url`, or a URL that is not
  `redis://` or `rediss://`, is a config error. Single-node URLs only. Needs Redis 5 or newer
  (tested on 7): the rate-limit script reads `TIME` before it writes.
- **Connection:** the root package `redis` (`redis.Open`) parses the URL, sets the pool and
  timeouts, adds tracing (`redisotel`, without command text) and pings once within
  `redis.connectTimeout`. A Redis that can't be reached fails boot with
  `redis: cannot connect to <host> (redis.url): …`; no error carries the password. `redis.go` here
  only decides whether to open it (`RedisFeatures`), maps `redis.*` to `redis.Config`, registers the
  closer and the health check; `readiness.go` adds that check to `/readyz`. Drivers take the plain go-redis `redis.UniversalClient` and their key
  prefix. Every process that boots the `App` (server, workers, operator commands) gets it here;
  remote CLI commands never touch Redis.
- **Shutdown and readiness:** the kernel closes the connection on shutdown (and a failed boot
  closes it). The `redis-health` worker pings every 5 s; while Redis does not answer, `/readyz`
  answers 503. It never stops the process.
- **Key prefix (shared Redis):** every key starts with `redis.keyPrefix` (letters, digits and
  `. _ : -`, 1-64 characters; a trailing `:` is added), then a namespace per feature (`rl:` for
  rate limits, `cache:` later). On a Redis shared by several deployments or environments, give
  each its own prefix (`othra:prod:`, `othra:staging:`) or its own database number in the URL
  (`redis://host:6379/2`). Never share a prefix between deployments that should not share limits.
  Othra never runs `FLUSHDB`, `KEYS` or `SCAN` over the instance.
- **Cache (later):** a cache gets its own `cache.*` block with `cache.store: memory | redis`,
  reuses this connection and puts its keys under `<prefix>cache:`.

## NATS

Othra has one NATS connection, `nats.*`, and opens it **only when a feature selects it**. Today
only the queue does (`queue.enabled: true` with `queue.driver: nats`, the default driver). With the
default config Othra never connects to NATS; a `nats.url` that no feature uses is ignored with one
INFO line.

- **Config:** `nats.url` (secret; `nats://[user:password@]host:4222`, several comma-separated, or
  `tls://`, `ws://`, `wss://`), `nats.user` and `nats.password` (secret, at least 16 characters) for
  one account, or `nats.token` (secret) for a server without accounts, not both; `nats.name` (the
  client name in NATS monitoring, default `othra`), `nats.connectTimeout` (10s). Env:
  `OTHRA_NATS_URL`, `OTHRA_NATS_USER`, `OTHRA_NATS_PASSWORD`, … The rules apply only while a
  feature uses NATS; then a missing `nats.url` or one that is not a NATS URL is a config error.
- **Connection:** the root package `nats` (`nats.Open`) dials until `nats.connectTimeout` (backoff
  250 ms to 2 s, 2 s per dial) and reconnects forever after that. Everything it reports goes to
  the app log, never stderr: each disconnect (WARN) and reconnect (INFO), asynchronous errors such
  as a slow consumer or a permissions violation (WARN, with the subject when there is one), and
  failed reconnect attempts (the first of an outage at WARN, the rest at DEBUG until it
  reconnects). A server that can't be reached fails boot with
  `nats: cannot connect to <host> (nats.url) …`; no error or log line carries the URL's
  credentials, the token or the password. `nats.go` here only decides whether to open it
  (`NATSFeatures`), maps `nats.*` to `nats.Config`, registers the draining closer and the health
  check. Drivers take the plain `*nats.Conn`.
- **Shutdown and readiness:** the kernel drains and closes the connection on shutdown (a failed
  boot closes it); the closer drains once, and a second `Close` returns the first result. The `nats-health` worker checks the connection every 5 s; while it is not
  connected (reconnecting or closed), `/readyz` answers 503. It never stops the process.
- **Shared server:** one NATS server can serve every app, with one account per app (the
  `OTHRA` account, user `othra`, as on `github.com/altalune-id/nats`). Accounts isolate apps,
  since every app uses the same stream names; never share an account between apps.

## S3

Othra has one S3-compatible connection, `s3.*` (Cloudflare R2, Garage, AWS), and opens it **only
when a feature selects it**. Today only file storage does (`storage.driver: s3`). With the default
config Othra never connects; an `s3.endpoint` that no feature uses is ignored with one INFO line.

- **Config:** `s3.endpoint` (the S3 API URL Othra calls), `s3.browserEndpoint` (the S3 API URL
  browsers upload to, when it differs; presigned URLs are signed for its exact host), `s3.region`
  (any value: `auto` for R2, the server's `s3_region` for Garage), `s3.bucket`, `s3.accessKeyID`
  and `s3.secretAccessKey` (secrets), `s3.usePathStyle` (true), `s3.timeout` (10s). Env:
  `OTHRA_S3_ENDPOINT`, `OTHRA_S3_BROWSER_ENDPOINT`, … The rules apply only while a feature uses S3:
  then every key but `browserEndpoint` is required, and an endpoint must be an `http(s)://` URL
  with a host and no credentials, query or fragment.
- **Connection:** the root package `s3` (`s3.Open`) builds one SDK client for server calls and a
  presign client that only swaps the endpoint for `s3.browserEndpoint`, then checks the bucket
  (`HeadBucket`) within `s3.timeout`. A bucket that can't be reached fails boot with
  `s3: cannot reach bucket "<bucket>" at <host> (s3.endpoint): …`; no error carries the keys.
  Checksums are sent only when an operation requires them, which R2 and Garage need. `s3.go` here
  only decides whether to open it (`S3Features`), maps `s3.*` to `s3.Config`, registers the closer
  and the health check; `readiness.go` adds that check to `/readyz`. The storage driver takes the
  plain `*s3.Client` fields (`S3`, `Presign`, `Bucket`).
- **Shutdown and readiness:** the kernel closes the idle connections on shutdown (a failed boot
  does too). The `s3-health` worker checks the bucket every 30 s; while it does not answer,
  `/readyz` answers 503. It never stops the process.

## File storage

`storage.driver` turns uploads on: `s3` (the S3 connection above) or `memory` (tests and development only).
`buildStorageDriver` (`storage.go`) puts the driver in `Kernel.Storage`, and `buildServices` builds
`Services.Storage`, a `storage.Service` (`internal/kernel/storage`) over that driver and the in-package `files`
store. Without a driver the service is disabled: every call returns `STO003` and `Enabled()` is false. Domains
declare a `storage.Purpose` and call `BeginUpload` (record a pending file and sign its PUT), `Verify` (HEAD and magic
bytes, outside any transaction), then `MarkReady` / `MarkDeleting` inside their own unit of work. The scheduler
runs `storage-sweep` every 15 min, once per org: it deletes the object and the row of every file marked deleting
and of every pending upload past `storage.upload.pendingTTL`, 100 per org per run.

## Signing keys

Every project has RS256 signing keys in `signing_keys` (FORCE RLS on its org **and** project), with the private key
sealed by the sealer (`secrets.encryptionKey`, required in every mode) and bound to its row by AAD. `buildKeys`
(`keys.go`) maps `keys.*` (`rsaBits`, `rotation.prePublish`, `rotation.overlap`) into `keys.Config` and builds
`Services.Keys`; `projectTenants` (`tenants.go`) enumerates every org's projects for the schedulers, each run scoped to its org and
project. A key moves `next` (published, not signing) → `active` (the only signer) → `retiring` (published until
`retire_after`) → `retired` (unpublished, deleted with its sealed key after 30 days). Rotate creates a `next` key;
`keys-promote` makes it active once `rotation.prePublish` has passed, and the old key retires for `rotation.overlap`;
`immediate` (CLI `--now`) promotes at once. `keys-promote` ticks every minute but reads Postgres only at start, when an
`activates_at` this process saw (a rotate, or a pending key from the last pass) is due, after a failed pass, and hourly;
the hourly pass catches a key rotated by another process. Under `serve --scheduler-only`, where another process serves
rotations, that fallback pass runs every `keys.rotation.prePublish` instead. `keys.Service.JWKS` returns the published keys as fixed bytes, cached
30 s per project and dropped on every change (`WithOnChange`).

## End users

`buildEndUsers` (`endusers.go`) builds `Services.EndUsers` over `end_users`, `browser_sessions`, `user_sessions`,
`end_user_terms` and `magic_links` (FORCE RLS on org **and** project), with `endUsers.*` mapped into `enduser.Config`.
Every call takes the `enduser.Project` the hosted page resolved from its issuer handle, so each read and write runs under
that project's scope; no definer lookup is needed. A magic link is 32 random bytes (only its SHA-256 is stored), lives
`endUsers.magicLink.ttl` (default 15 min), is used once by an atomic update, and a resend inside
`endUsers.magicLink.resendAfter` (60 s) issues nothing; `SendLink` enqueues the email in the link's unit of work, and
`IssueLink` returns the URL without mailing. A redeem creates the end user (verified), the browser session
(its cookie secret stored as SHA-256 and rotated at every sign-in) and the user session; a second Continue from the same
browser succeeds. A browser session lives `endUsers.session.idle` (30 days) since last use and at most
`endUsers.session.absolute` (90 days), holding at most `endUsers.session.maxAccounts` (20) accounts. `Session` and
`NeedsTerms` are the single lookups `/authorize` reuses. A redeem and a terms acceptance each log one line with the
project, end user and user session public ids (never the email, IP or token); consent rows are read and append only. The `enduser-prune` job removes expired links and ended or
expired sessions every hour.

Every way a user session ends (sign-out on the browser, RP-initiated logout, the portal's `EndUserSession`/`EndOtherSessions`,
the admin's revoke) ends it and revokes its grants in one unit of work, through `enduser.Grants`, which boot fills over `grant.Service.RevokeUserSession` (`account.go`, `endUserGrants`: sign-out
maps to `sign_out`,
logout to `end_session`; `offline_access` grants outlive both). `Sessions` lists an end user's live sessions on every browser,
`UpdateName` sets the name, and `ListEndUsers` pages them newest first by email prefix for the admin view. A redeem that
would create an end user with the email link off is refused unless it links the pending Google identity it carries.

## Grants and tokens

`buildGrants` (`grants.go`) builds `Services.Grants` over `authorization_codes`, `grant_families`, `access_tokens` and
`refresh_tokens` (FORCE RLS on org **and** project), with `oauth.*` mapped into `grant.Config` (`codeTTL` 60 s,
`accessTokenTTL` 15 min, `refresh.idle` 30 days, `refresh.absolute` 90 days). Codes, access tokens and refresh tokens
are 32 random bytes; only their SHA-256 is stored and none is logged. A code is spent once, in one unit of work that
locks it, checks the client, the `redirect_uri` when sent and the S256 verifier, and starts a grant family (its
`public_id` is the `sid`); a replayed code revokes that family. A family gets a refresh token only when the client
holds `refresh_token` and `offline_access` was granted; every refresh rotates it, and a reused token, or another
client presenting it, revokes the family. Sign-out and end-session revoke the user session's families except `offline_access` ones, which
outlive the sign-in (OIDC Core §11; `RevokeUserSession`); end-session also revokes the hinted family whatever its scope
(`RevokeFamily`). A grant without a resource gets an opaque access token, the only token `/oauth2/userinfo` accepts.
A grant bound to a resource server (RFC 8707: `resource` at authorize, then absent or equal at `/token` and refresh,
else `invalid_target`) gets an RS256 `at+jwt` from `grant.AccessTokens`, which boot fills with `accessTokenSigner`
over `keys.Signer.Mint`: `aud` the server's identifier, `client_id`, `sub`, `sid`, `auth_time`, a nanoid `jti` and
`scope` with that server's scopes only. Every token request rechecks through `grant.Audiences` that the
server still admits the client and scopes, else `invalid_grant`; deleting a resource server cascades to its grants.
Both formats are stored by hash, so `Access` and `Revoke` look either up once. `POST /oauth2/revoke` (RFC 7009) uses
the `/token` client authentication: a refresh token revokes its family, an access token only itself, and an unknown
or another client's token answers 200 with no effect.

`buildIssuerRoutes` (`http.go`) gives `oidc.Web` the token endpoint's ports when grants, clients, end users and keys
exist: `client.Service.Authenticate` (secrets with their hashes, for `Client.VerifySecret`), `Services.Grants`,
`enduser.Service.EndUser` and `keys.NewSigner(Services.Keys)` for RS256 ID tokens that live `oauth.idTokenTTL`
(5 min). `keys.rotation.overlap` must cover the longer of the access and ID token lifetimes plus the JWKS max-age.
The `grant-prune` job removes, every hour per project, expired codes and tokens, used codes after a day, and
families revoked a week ago or unused for `oauth.refresh.idle`. Discovery adds `revocation_endpoint`, `consent` in
`prompt_values_supported` and `client_id_metadata_document_supported`, true only while the project has a verified
resource server that admits CIMD clients (the `oidc.NewResolver` CIMD port, `Services.ResourceServers`).

`personaltokens.go` builds `Services.PersonalTokens` (`pat.Service`) over `personal_tokens` (FORCE RLS on org **and**
project) and gives it the `resourceserver` and `enduser` adapters. A personal token is `othra_pt_` + 43 base62 + a
6-character CRC32, stored as `sha256$<hex>` with a 4-character hint, bound to one resource server that takes personal
tokens (admissible, `accept_personal_tokens` and a live introspection secret; switching on needs an admissible server), and never a JWT. When the token endpoint is wired and
resource servers, personal tokens and clients exist, `buildIntrospection` gives `oidc.Web.WithIntrospection` the
introspection ports and `oidc.Resolver.WithIntrospection` makes discovery add `introspection_endpoint` and
`introspection_endpoint_auth_methods_supported` (`client_secret_basic`, `client_secret_post`). `POST
/oauth2/introspect` (RFC 7662) authenticates the resource server by its public id and an `othra_rs_` secret
(`resourceserver.Service.Authenticate`); an `othra_pt_` token goes to `pat.Service.Introspect`, any other to
`grant.Service.Access`, and a token is active only when it is bound to the caller. Every other case answers the same
`{"active":false}`. `/oauth2/userinfo` refuses personal tokens (`invalid_token`), and `/oauth2/revoke` answers 200
without touching them. The `pat-usage` worker batches `last_used_at`, and the `pat-prune` job drops tokens revoked or
expired over 30 days ago, hourly per project.

## Hosted sign-in pages

`buildHosted` (`hosted.go`) builds `internal/oauth/hosted` over `Services.EndUsers` (through the `hostedUsers` adapter)
and `Services.IssuerResolver`, and adds it to the hosted pages when `Services.EndUsers` is set. It serves `/login` (the
email form or the account picker), `/login/sent`, `/login/resend`, `/login/verify` (a GET moves the link token out of the
URL into a cookie holding the link's id, a POST redeems), `/login/select`, `/login/signout`, `/terms`, `/account/`,
`/signed-out` and a branded catch-all 404 under `/p/{handle}/`. Every POST needs its form's CSRF token
(`issued_at ‖ HMAC(cookie ‖ project ‖ form ‖ issued_at)`, bound to the `__Secure-othra_csrf` cookie, renewed at sign-in,
valid `endUsers.csrf.maxAge`, default 1 h) behind the cross-origin check. The CSRF and cookie keys are derived from
`http.stateSecret`, one per purpose. The browser session cookie `__Secure-othra_eu` (`Path=/p/<handle>/`) carries the
signed secret; the store keeps its hash. `return_to` passes `hosted.ReturnTo` on every hop. Every magic-link send
(login, resend, Google collision) is limited per client IP across every project, so more projects never mean more mail,
and per email and project; redeems and the other forms are limited per client IP and project, all on
`Services.AuthLimiter`. The per-email send limit and the resend
cooldown answer like a sent link. The mail is from the display name of `mail.from` (`Othra` when it has none), never the
project's; the project's name appears in the subject and body only, with Reply-To the project's support email, in the
request's language. Signing an account out also revokes its grants, in the same unit of work (`enduser`'s `Grants` port, below).

When `Services.Grants`, `Services.Clients`, `Services.Keys`, `Services.ResourceServers` and `Services.Consents` are set,
`buildHosted` also serves `/oauth2/authorize`, `/consent` and `/oauth2/end-session` (GET and POST) through the `hostedOAuth`
adapter: clients from `client.Service.Get`, a request's `resource` from `resourceserver.Service.Resolve` (exact identifier,
admissible, linked; its scopes narrowed to the link's pin), an `https://` `client_id` admitted through
`resourceserver.Service.ForMetadataClient` and `client.Service.Admit` (CIMD), the consent decision from `consent.Decide` over
`consent.Service.Find`, approvals recorded by `consent.Service.Grant`, codes from `grant.Service.IssueCode` (bound to the
resource server), `id_token_hint` checked by `keys.Verifier.VerifyIDTokenHint`,
and end-session through `grant.Service.RevokeFamily` and `enduser.Service.EndSession`, which revokes the user session's grants itself. The re-entry
marker `othra_t` is signed with its own `http.stateSecret` purpose key and lives as long as a magic link. Both POST routes
are exempt from the cross-origin check (`hosted.CrossSitePOSTs`): relying parties post them from their own origin, and
the end-session confirm form keeps its CSRF token.

When `Services.Federation` is set, `buildHosted` also serves sign-in with Google (`wireFederation`, `federation.go`): the
login page shows the button while the project's Google upstream is on, `POST /federation/google/start` (CSRF form
`federation`; a GET answers 405) seals the attempt's state, nonce, PKCE verifier, `return_to` and mode into
`__Secure-othra_fed` (`Path=/p/<handle>/federation/`, 10 min, AES-GCM with its own `http.stateSecret` purpose key and the
project as AAD) and answers 303 to `GET /federation/google/continue`, a Continue page whose meta refresh leaves for Google,
so the hosted CSP keeps `form-action 'self'`. `GET /federation/google/callback` spends the cookie first, then completes the
round trip and signs the end user in (or links the identity to the account that started an `intent=link`).
A `federation.CollisionError` never links: with the project's email link on, the callback mails the existing account a
magic link whose `magic_links.pending_identity` holds the upstream identity (it skips the resend cooldown), sets
`__Secure-othra_link` (signed with the link's public id, `Path=/p/<handle>/login/verify`, the magic-link TTL). Either way
it sets the signed flash `__Secure-othra_collision` and answers 303 to `GET /federation/linking`, which renders the
collision page (SIG020 with the email link off) and is safe to reload: the spent code never sits in the address bar. Redeeming the link on the browser that holds that cookie asks to add
Google, and "Add Google and continue" calls `federation.Service.Link` inside the redeem's unit of work through
`RedeemRequest.Confirm` (SIG018 rolls the sign-in back); "Continue without Google" or another device signs in plainly.
`POST /account/unlink` (CSRF form `federation`) calls `federation.Service.Unlink` with the project's email-link switch,
so the last sign-in method stays (SIG019).

## Upstream IdPs

`buildUpstreams` (`upstream_admin.go`) builds `Services.Upstreams` over `upstream_providers` (FORCE RLS on org **and**
project), serves `UpstreamService` over Connect and MCP, and seals each client secret with the app sealer; no surface
returns it. The email-link guard (PRJ010) runs on both sides of the switch, each in its unit of work and each locking the
project row first: disabling or deleting the last enabled upstream while the email link is off is refused
(`upstreamGuard` over `project.Service.LockEmailLink`), and turning the email link off is refused unless an upstream is on
and every end user has an identity (`projectSignInMethods` over `upstream.Service.AnyEnabled` and
`federation.Service.EveryEndUserLinked`). A magic-link redeem that would create an end user re-reads the switch under
the same lock (the `enduser.NewService` sign-in switch, `projects`), so a sign-up link mailed before the email link went off is
SIG002. Deleting an upstream with linked identities is UPS004. `upstreams.google`
seeds the console project `/p/system` once (`seedUpstreams` as install's console-project hook) and never overwrites; every
boot whose client id differs logs one warning (`logUpstreamDrift`), and the console's row wins.

## Federation

`buildFederation` (`federation.go`) builds `Services.Federation` over `end_user_identities` (FORCE RLS on org **and**
project) when `Services.Upstreams` is set. It reaches the upstream IdPs through `oidcrp` (discovery cached 24 h, JWKS
15 min) over an `httpclient` with a 10 s timeout, no redirects and `upstreams.allowPrivateHosts`; one `oidcrp.Client` is
cached per upstream, client id, secret, redirect URI and issuer. Credentials come from `upstream.Service.Credentials`;
`upstreams.google.issuerOverride` swaps Google's issuer for a qa fake IdP. End users go through the `federatedUsers`
adapter over `enduser.Service` (`EndUserIDByEmail`, `CreateFederated`, `SignInFederated` with method `google`), in the
identity's unit of work. A known (issuer, subject) signs its end user in. A verified email that no end user has creates one
only when Google is authoritative for it (`@gmail.com`, `@googlemail.com`, or an `hd` claim). Any other email is a
`federation.UnprovenEmailError`: hosted mails a sign-up link carrying the pending identity and binding cookie, and answers
303 to `/federation/linking`. Redeemed on that browser, `RedeemRequest.Confirm` links the identity to the end user the
redeem creates, in one unit of work. That is the one case where a redeem creates an end user with the email link off. Another
browser gets a plain email sign-up, refused when the email link is off. An email another end user has is a
`federation.CollisionError` with nothing linked. Link, unlink and refused sign-ins
log one line each with public ids only, never the code, tokens or email.

## OAuth clients

`buildServices` builds `Services.Clients` over `oauth_clients` and `oauth_client_secrets` (FORCE RLS on org **and**
project), with `project.Service` as its issuer lock: creating a client locks the project's issuer handle in the same
unit of work. A client's `public_id` is its OAuth `client_id`. Web clients are confidential (`client_secret_basic`),
CLI clients public (`none`, loopback redirect URIs, any port); `internal/oauth/redirecturi` checks every redirect and
sign-out URI on create and update. Secrets are `othra_cs_` + 32 random bytes, stored as `sha256$<hex>` with a 4-character
hint, shown once by Generate or Rotate, and created, rotated and revoked only by a signed-in person; no MCP tool returns
one. A rotation keeps the old secret working for its grace (0 to 7 days) and ends any older one, so at most two are live.
Each secret change logs one line with the client and secret public ids.

## Resource servers

`buildResourceServers` (`resourceservers.go`) builds `Services.ResourceServers` over `resource_servers` and
`oauth_client_resources` (FORCE RLS on org **and** project). Its ports: `rsIssuers` (the project's public id and issuer URL, and
`project.Service.LockIssuerHandle`, which the first server's create runs in its own unit of work), `rsPeople` (a user's
public id for the trust log line) and `rsClients`
(client ids and names through `client.Service`). The verifier GETs `https://<host>/.well-known/oauth-protected-resource<path>`
over `httpclient` with the SSRF filter, no redirects, `resourceServers.verification.timeout` (default 5 s) and a 64 KiB body
limit; it passes when `resource` equals the identifier and `authorization_servers` holds the project's issuer.
`resourceServers.verification.allowPrivateHosts` turns the SSRF filter off; config refuses it in production and in cloud.
"Verify now" only promotes, at most once per server every 10 s. The `resource-servers-verify` job runs every
`resourceServers.verification.interval` (default 1 h) per project and re-checks untrusted servers last checked more than
`staleAfter` (default 24 h) ago, 100 at a time; a verified server fails after 3 failed checks in a row. Trust without
verification is available when `mode` is `selfhosted`; trust and state changes log one line each, naming public ids only.
`SetResourceServerAdmission` sets a server's CIMD admission (off by default; on only while admissible; allowed hosts;
all scopes or a pin) and re-pins the links of its CIMD clients in the same unit of work. `rsClients` resolves link names
with `client.Service.ByIDs`, CIMD shadow clients included. `rsLinks` lets `client.Service.Admit` link an admitted shadow
client to its server through `resourceserver.Service.LinkMetadataClient`, in the admission's unit of work.

## Consents and CIMD clients

`buildConsents` (`consents.go`) builds `Services.Consents` over `scope_consents` (FORCE RLS on org **and** project): one row per
end user, client and resource server (none for an OIDC-only request), whose scopes only grow. It also gives `Services.Clients`
the CIMD fetcher (`client.NewMetadataFetcher`: `httpclient` with the SSRF filter, no redirects, `oauth.cimd.fetchTimeout`,
`oauth.cimd.allowPrivateHosts` for development only), the cache bounds `oauth.cimd.cacheMin`/`cacheMax` (default 1 h within
them), `oauth.cimd.maxBytes`, the public base host as the refused `client_id` host, and `consent.Service.ForgetClient` for a
refetched document whose name or redirect URIs changed. Boot gives `Services.Clients` the auth limiter once it exists, for
the `cimd-fetch-url` (6 a minute) and `cimd-fetch-host` (30 a minute) rules. A shadow client (`registration_kind = 'cimd'`) is
native, public, `none` and `require`; its wire `client_id` is its metadata URL, and only deleting it changes it. The
`client-prune-shadows` job deletes, hourly per project, the shadows whose document expired over 7 days ago and that hold no
consent and no live grant.

Boot gives `Services.Consents` its grants (`consentGrants` over `grant.Service.LiveFamilies` and `RevokeClient`) and the
transactor, after `buildGrants`. `ConnectedApps` is the union of an end user's consents and live grant families, grouped by
client (an implicit first-party client shows while it has a live family). `Disconnect` deletes the end user's consents
for one client across resource servers and revokes every family of that client, offline ones too, with `consent_revoked`,
and drops its unused codes, all in one unit of work; with neither it is `ACC003`. The portal's slice names clients and
servers through `consentDirectory` (`client.Service.Get`/`ByIDs`, `resourceserver.Service.List`).

## Queue

`queue.enabled` (default false) turns the job queue on and `queue.driver` picks what carries it.
`Kernel.Queue` is the driver-agnostic `queue.Queue` (`internal/kernel/queue`: jobs, broadcasts,
handlers, listeners, `Declare`, `Submit`, `Emit`, `Consumer`, `Listener`); it imports no driver.
`buildQueue` (`queue.go`) picks the driver:

- **off:** `queue.Disabled`: Submit and Emit do nothing, and no consumer or listener runs.
- **`nats`** (the only driver): `internal/kernel/queue/nats` on the shared NATS connection. It
  creates the streams `WORK`, `DLQ` and `BROADCAST` (subjects `jobs.>`, `dlq.jobs.>`,
  `broadcast.>`) and one durable consumer per job. The names are the same in every Altalune app;
  the NATS account keeps apps apart.

A new driver is one more `case` in `buildQueue` and one more package under `internal/kernel/queue/`.
`Boot` builds the consumer (`k.Queue.Consumer`) unless the consumer is off, and the broadcast
listener (`k.Queue.Listener`, which starts at the stream's next message) whenever the queue is on.

## Rate limits

Othra's own rate limiter has one switch per group, and all groups share one store. The groups are
`auth` (`rateLimit.auth.enabled`), **on by default** with the `memory` driver, so a default deploy limits the
admin sign-in and the hosted end-user pages and forms, and `api` (`rateLimit.api.enabled`, also **on by default**:
`/api` and `/mcp` credentials per client IP and calls per principal). A deployment that limits at the edge (a CDN, nginx, an API gateway)
may turn it off. With every group off, no store and no janitor exist and every group gets `ratelimit.Disabled()`,
which allows every call.

- **Driver:** `rateLimit.driver` picks the store: `memory` (default, per server) or `redis` (shared by
  every server). The memory store runs GCRA over a map of at most
  `rateLimit.maxKeys` keys (default 100 000), and the `ratelimit.janitor` worker drops refilled
  keys every minute. When it is full, a new key first drops refilled keys (at most once a second),
  then is refused (429) if the store is still full, so a flood of unique IPs or emails can lock out
  new visitors until keys refill. Size `maxKeys` above the distinct IPs and emails you expect in 15
  minutes; each key costs roughly 100 bytes, so the default is about 10 MB. `rateLimit.maxKeys`
  applies to `memory` only.
- **Redis store:** `internal/kernel/ratelimit/redis` runs the same GCRA in one Lua script, so every server counts
  against one limit and gives the same answers as `memory`. Each key is
  `<redis.keyPrefix>rl:<rule>:<subject>` and holds the next allowed time in ms; it expires by itself
  once fully refilled (no janitor). Time comes from Redis `TIME`, so servers with drifting clocks
  still agree. It uses the shared connection (see Redis above); a Redis error or timeout fails closed
  (503), and `/readyz` reports not ready while Redis does not answer.
- **Per instance:** the memory store counts on one replica only. With several replicas, limit at the
  edge or use `driver: redis` to share the limits across servers.
- **Where (auth group):** `buildRoutes` hands one `layout.Limits` (the auth limiter,
  `http.clientIPHeader` and `http.trustedProxyHops`) to the login page and the invite pages. `POST /login` counts every attempt per
  client IP (60 per 15 minutes) and failed attempts per email hash (10 per 15 minutes, 5 at once; a
  success clears it). The invite link and page count 60 an hour per IP; invite join and accept, 20
  an hour per IP. A refused form answers 429 with `Retry-After` and a generic message (JSON
  `AUT003` for `/login` with `Accept: application/json`); a failing store answers 503 (fail
  closed). Known and unknown emails get the same answer, limiter on or off.
  `POST /forgot-password` counts 20 an hour per IP and 3 an hour per email; opening a reset link,
  its form and setting the password count 20 an hour per IP.
  `/oauth2/token` counts 120 a minute per project and client IP (`oauth-token-ip`) and 30 a minute per
  project, client IP and `client_id` (`oauth-token-client-ip`); `/oauth2/userinfo` counts 300 a minute per
  project and client IP (`oauth-userinfo-ip`); `/oauth2/revoke` 60 a minute per project and client IP (`oauth-revoke-ip`);
  `/oauth2/introspect` 600 a minute per project and client IP, failed authentications included (`oauth-introspect-ip`), and 600
  a minute per project and authenticated resource server (`oauth-introspect-server`). They answer 429 with `Retry-After` and fail open when the
  store fails, so the apps keep their tokens through a Redis outage.
  Every hosted page view (`GET` sign-in, sent, verify, terms, consent, linking, federation continue,
  signed-out, the portal index and the hosted 404) counts 600 a minute, 300 at once, per client IP across every project
  (`hosted-page-ip`), before the project lookup; it answers 429 with `Retry-After` and fails closed. The
  authorize and end-session pages keep their own per-project limit instead.
  The portal API (`account.v1`) counts every write per project and user session, 30 a minute (`account-write-session`), and
  personal-token creation 10 an hour (`account-token-create-session`); reads are not counted. A limit answers `AUT003`
  (`resource_exhausted`); a failing store fails closed.
- **Where (api group):** `guardCredentials` charges every `/api` (Connect) and `/mcp` request that carries a
  credential (an `Authorization` header or a session cookie) to `api-auth-fail-ip` (20 a minute, 60 at once,
  per client IP) before any key lookup, token verification or database work. Each request gets its
  token back when it ends, unless authentication noted a failed credential or the client hung up, so only
  failed and in-flight checks stay counted. Then `api-principal` (600 a minute, 120 at once, per API key or
  person) counts each authenticated call; a refused principal keeps its IP charge. A refusal answers 429:
  Connect `resource_exhausted`, MCP `AUT003` with `Retry-After`. A failing store answers 503 (fail closed).
- **Request deadline:** every Connect call on `/api` and every `/mcp` request is cut after 10 s
  (`requestDeadline`): Connect answers `deadline_exceeded`, MCP answers 503 `DEADLINE_EXCEEDED`. A typed app
  error keeps its own code. `VerifyResourceServer` and the MCP tool `resource_server_verify` run without it,
  because they fetch the resource server's metadata under `resourceServers.verification.timeout` (up to 1 min),
  and so does `CompleteProjectLogoUpload`, which waits on object storage under its own timeout.
- **Client IP:** `layout.ClientIP` keys on `RemoteAddr`, or, when `http.trustedProxyHops` (env
  `OTHRA_HTTP_TRUSTED_PROXY_HOPS`) is n >= 1, on the n-th `X-Forwarded-For` entry counted from the
  right. Each trusted proxy appends the address it saw, so entries further left are whatever the
  client sent. IPv6 is keyed by its /64. If the header has fewer than n entries, or that entry is
  not an IP, `RemoteAddr` is used, never an entry further left.
  - `0` (default): no proxy, Othra faces the internet.
  - `1`: one proxy, e.g. Cloudflare only, or nginx only (`proxy_add_x_forwarded_for`).
  - `2`: two proxies, e.g. Cloudflare in front of nginx.

  When `http.clientIPHeader` (env `OTHRA_HTTP_CLIENT_IP_HEADER`) names a header, such as `X-Real-Ip`
  on Railway, a parseable IP in its first value wins over both; otherwise the rules above apply.
  Set it only when the edge overwrites that header on every request, or a client picks its own key.

  **The origin must accept traffic only from the trusted proxies** (a firewall, or Cloudflare's
  IP ranges only); a client that reaches Othra directly can write any `X-Forwarded-For` it likes.
  With the setting too low behind proxies, every client shares a proxy IP, so the per-IP limits
  (60 sign-ins per 15 minutes) apply to the whole site.

## Background workers

The supervisor runs these next to the HTTP server.

| Worker                    | What it does                                                                                                                                                                                                                                                                                                                                                   | When it runs                                                     |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| `http`                    | the HTTP server (all surfaces above)                                                                                                                                                                                                                                                                                                                           | always                                                           |
| `db-health`               | pings the pool at start, then only when `/readyz` asks                                                                                                                                                                                                                                                                                                         | always                                                           |
| `redis-health`            | pings Redis every 5 s; `health` reads it for `/readyz`                                                                                                                                                                                                                                                                                                         | when a feature uses Redis                                        |
| `nats-health`             | checks the NATS connection every 5 s; `health` reads it for `/readyz`                                                                                                                                                                                                                                                                                          | when a feature uses NATS                                         |
| `s3-health`               | checks the S3 bucket every 30 s; `health` reads it for `/readyz`                                                                                                                                                                                                                                                                                               | when a feature uses S3                                           |
| `outbox`                  | claims due outbox entries, delivers signed webhooks (never follows a redirect; reaches private addresses only outside production or with `outbox.allowPrivateHosts`, refused in cloud); sweeps at start, after an enqueue commits, a tick after a failed claim or a full batch, when a retry it scheduled falls due, and every `outbox.idlePoll` (default 5 s) | always                                                           |
| `mailqueue.send`          | claims due queued mail, sends it through the mailer, erases the sealed payload once sent or failed; sweeps at start, after an enqueue commits, a tick after a failed claim, at once after a full round, when a retry it scheduled falls due, and every `mail.idlePoll` (default 5 s)                                                                           | always                                                           |
| `apikey-usage`            | batches API keys' `last_used_at` writes every 30 s (a `kernel/usage` worker, flushed per tenant)                                                                                                                                                                                                                                                               | always                                                           |
| `pat-usage`               | batches personal tokens' `last_used_at` writes every 10 min (a `kernel/usage` worker, flushed per tenant)                                                                                                                                                                                                                                                      | always                                                           |
| `client-usage`            | batches OAuth clients' `last_used_at` writes every 10 min, one per token issue (a `kernel/usage` worker, flushed per tenant)                                                                                                                                                                                                                                   | always                                                           |
| `ratelimit.janitor`       | drops rate limit keys that have fully refilled, every minute                                                                                                                                                                                                                                                                                                   | when a rate limit group is on and `rateLimit.driver` is `memory` |
| `scheduler`               | cron jobs (expired-session sweep, file storage sweep when `storage.driver` is set, `keys-promote` every minute and `keys-prune` hourly per project, `resource-servers-verify` every `resourceServers.verification.interval` per project, `enduser-prune`, `grant-prune`, `pat-prune` and `client-prune-shadows` hourly per project)                            | `scheduler.enabled`, unless `--no-scheduler` or consumer-only    |
| queue consumer / listener | queue handlers (none yet)                                                                                                                                                                                                                                                                                                                                      | when `queue.enabled`                                             |

## Files

| File                                                     | Builds                                                                                                                                                                                                                                                                |
| -------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `boot.go`                                                | `Boot`: the order above                                                                                                                                                                                                                                               |
| `services.go`                                            | `Services` and every domain service, plus the port adapters                                                                                                                                                                                                           |
| `publicids.go`                                           | `publicIDs`: public id ↔ id for the surface handlers                                                                                                                                                                                                                  |
| `auth.go`                                                | secrets, session store, first boot, install state                                                                                                                                                                                                                     |
| `system.go`                                              | `Services.Install` and its console URIs, the console SPA's routes for server-side links (`consolePages`), the every-boot console client reconcile, the upstream seed drift line                                                                                       |
| `consolerp.go`                                           | `buildConsoleRP`: the console's relying party at `/p/system`, built on first use over the in-process transport                                                                                                                                                        |
| `http.go`                                                | API and MCP handlers and their authn chains, web routes, session middleware, CSRF, the HTTP handler                                                                                                                                                                   |
| `mcp.go`                                                 | MCP server, its tools, MCP OAuth (verifier, RFC 9728 document, Othra's own resource server)                                                                                                                                                                           |
| `resourceservers.go`                                     | `Services.ResourceServers`, its config and its project and client adapters                                                                                                                                                                                            |
| `personaltokens.go`                                      | `Services.PersonalTokens`, its `pat-usage` worker, its adapters, and the introspection ports                                                                                                                                                                          |
| `endusers.go`                                            | `Services.EndUsers` and its config                                                                                                                                                                                                                                    |
| `grants.go`                                              | `Services.Grants` and its config                                                                                                                                                                                                                                      |
| `hosted.go`                                              | the hosted sign-in pages, their keys and config, and the `enduser` adapter                                                                                                                                                                                            |
| `tenants.go`                                             | `projectTenants`: every org's projects, each scoped to its org and project, for the per-project scheduler jobs                                                                                                                                                        |
| `console.go`                                             | console SPA handler                                                                                                                                                                                                                                                   |
| `outbox.go`, `schedulers.go`, `consumers.go`, `queue.go` | workers                                                                                                                                                                                                                                                               |
| `mail.go`                                                | the mailer driver (`mailer/console`, `mailer/smtp` or `mailer/resend`, picked by `mail.driver`), the sealed mail queue (`Services.MailQueue`) and its send worker                                                                                                     |
| `ratelimit.go`                                           | the rate limit store (`internal/kernel/ratelimit/memory` or `internal/kernel/ratelimit/redis` on the shared connection, picked by `rateLimit.driver`) and one `ratelimit.Limiter` per group (`Services.AuthLimiter`); a group that is off gets `ratelimit.Disabled()` |
| `redis.go`                                               | the shared Redis connection (root `redis`, only when a feature selects it), its closer and its `redis-health` readiness worker                                                                                                                                        |
| `nats.go`                                                | the shared NATS connection (root `nats`, only when a feature selects it), its draining closer and its `nats-health` readiness worker                                                                                                                                  |
| `s3.go`, `storage.go`                                    | the shared S3 connection (root `s3`, only when a feature selects it), its closer and its `s3-health` readiness worker; the file storage driver picked by `storage.driver` and `Services.Storage`                                                                      |
| `readiness.go`                                           | the `/readyz` checks: the `db-health` monitor, plus `redis-health`, `nats-health` and `s3-health` when those connections are open                                                                                                                                     |
| `db.go`, `sealer.go`, `telemetry.go`                     | the `db.Pool` from `pg.Open` (writer, optional reader), migrations, the `db-health` monitor, sealer, telemetry                                                                                                                                                        |
| `options.go`, `app.go`, `remote.go`                      | boot options, the running `App` and its operator actions, the CLI graph                                                                                                                                                                                               |

## Add a domain

1. Create `internal/<domain>` with the files above. Put its consumed interfaces in `ports.go`.
2. In `services.go`, add the store and service to `Services` and build them in `buildServices`.
3. For each surface it has:
   - **Connect:** `controlplane.Services` + `server.go`, and every RPC in `internal/permission`.
   - **CLI:** `<domain>/cli.go` (`NewCmd`), added in `internal/cli/root.go`.
   - **MCP:** `mcp.go`.
   - **Web:** `buildRoutes` in `http.go`.
   - **Readiness:** pass its check to `health.NewService` in `boot.go`.
4. Add a worker or scheduler job in `boot.go` / `schedulers.go` if it needs one.
5. Update this README: both diagrams, the domains table and the workers table.

The full checklists for this and every other kind of change are in [docs/howto](../../docs/howto/README.md), starting with [module](../../docs/howto/module.md).
