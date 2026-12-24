//go:build integration

package boot

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/internal/apikey"
	"github.com/altalune-id/othra/internal/health"
	"github.com/altalune-id/othra/internal/kernel/authz"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	mcpinternal "github.com/altalune-id/othra/internal/mcp"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/org/member"
	"github.com/altalune-id/othra/internal/permission"
	"github.com/altalune-id/othra/internal/project"
)

type lockdown struct {
	h    http.Handler
	svcs *Services
	cfg  config.Config
}

func newLockdown(t *testing.T, cfg config.Config) *lockdown {
	t.Helper()
	cfg.HTTP.StateSecret = strings.Repeat("s", 40)
	cfg.Secrets.EncryptionKey = testKeyHex
	cfg.Auth.SessionTTL = 24 * time.Hour
	svcs, cfg := migratedServices(t, cfg)
	svcs.Caps.EnvGenesis = cfg.Auth.Mode == config.AuthModeLocal
	require.NoError(t, firstBoot(t.Context(), cfg, svcs, testLogger(), false))
	required, err := installRequired(t.Context(), svcs)
	require.NoError(t, err)
	svcs.InstallRequired = required
	mcpCfg := cfg
	mcpCfg.MCP.Enabled = true
	svcs.MCPTokens, err = buildMCPTokens(mcpCfg, svcs, http.NewServeMux())
	require.NoError(t, err)
	mcpServer := buildMCPServer(mcpCfg.MCP, svcs, testLogger())
	resource, docs, err := buildMCPResource(mcpCfg, svcs, testLogger())
	require.NoError(t, err)

	console := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("console")) })
	h := buildHTTPHandler(httpSurfaces{
		probes:          health.NewWeb(health.NewService()),
		api:             buildAPIHandler(svcs, nil, cfg.API, "", testLogger()),
		mcp:             buildMCPHandler(mcpServer, svcs, resource, testLogger()),
		mcpDocs:         docs,
		console:         console,
		consoleGate:     buildConsoleGate(cfg, svcs),
		routes:          buildRoutes(cfg, svcs, nil, nil, nil),
		session:         buildSessionMiddleware(cfg.HTTP.BasePath, svcs, nil),
		installRequired: required,
	})
	return &lockdown{h: h, svcs: svcs, cfg: cfg}
}

func (l *lockdown) do(method, path string, header http.Header, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	maps.Copy(req.Header, header)
	rec := httptest.NewRecorder()
	l.h.ServeHTTP(rec, req)
	return rec
}

func connectJSON() http.Header {
	return http.Header{"Content-Type": {"application/json"}}
}

func mcpJSON() http.Header {
	return http.Header{"Content-Type": {"application/json"}, "Accept": {"application/json, text/event-stream"}}
}

const listTools = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

func (l *lockdown) sessionCookie(t *testing.T) string {
	t.Helper()
	p, err := l.svcs.Auth.LoginLocal(t.Context(), authCredentials("root@example.com", "genesis-password"))
	require.NoError(t, err)
	sid, err := session.NewID()
	require.NoError(t, err)
	require.NoError(t, l.svcs.Sessions.Save(t.Context(), sid, p, time.Now().Add(time.Hour)))
	return session.CookieName + "=" + session.Sign(l.svcs.StateSecret, sid)
}

func localLockdown(t *testing.T) *lockdown {
	t.Helper()
	cfg := devLocalConfig()
	cfg.Auth.Genesis = config.GenesisConfig{Email: "root@example.com", Password: "genesis-password"}
	return newLockdown(t, cfg)
}

// no credential is refused on every surface; sign-in pages, legal, static and probes stay open.
func TestLockdown_NoCredential(t *testing.T) {
	l := localLockdown(t)

	rec := l.do(http.MethodPost, "/api/org.v1.OrgService/ListOrgs", connectJSON(), `{}`)
	assert.Equal(t, http.StatusUnauthorized, rec.Code, "/api")

	rec = l.do(http.MethodPost, "/mcp", mcpJSON(), listTools)
	assert.Equal(t, http.StatusUnauthorized, rec.Code, "/mcp")
	assert.Equal(t, `Bearer resource_metadata="http://localhost:5150/.well-known/oauth-protected-resource/mcp"`, rec.Header().Get("WWW-Authenticate"))

	for path, want := range map[string]string{
		"/console/":             "/login?return_to=%2Fconsole%2F",
		"/console/o/x/projects": "/login?return_to=%2Fconsole%2Fo%2Fx%2Fprojects",
		"/console/o/x?tab=keys": "/login?return_to=%2Fconsole%2Fo%2Fx%3Ftab%3Dkeys",
	} {
		rec = l.do(http.MethodGet, path, nil, "")
		assert.Equal(t, http.StatusSeeOther, rec.Code, path)
		assert.Equal(t, want, rec.Header().Get("Location"), path)
	}

	for _, path := range []string{
		"/login", "/terms", "/privacy", "/static/favicon.ico", "/healthz", "/readyz", "/.well-known/oauth-protected-resource/mcp",
	} {
		rec = l.do(http.MethodGet, path, nil, "")
		assert.Equal(t, http.StatusOK, rec.Code, path)
	}
	rec = l.do(http.MethodGet, "/install", nil, "")
	assert.Equal(t, http.StatusSeeOther, rec.Code, "/install")
	assert.Equal(t, "/login", rec.Header().Get("Location"))
}

func TestLockdown_CredentialsWork(t *testing.T) {
	l := localLockdown(t)
	cookie := l.sessionCookie(t)

	rec := l.do(http.MethodGet, "/console/o/x/projects", http.Header{"Cookie": {cookie}}, "")
	assert.Equal(t, http.StatusOK, rec.Code, "console with a session")
	h := connectJSON()
	h.Set("Cookie", cookie)
	rec = l.do(http.MethodPost, "/api/org.v1.OrgService/ListOrgs", h, `{}`)
	assert.Equal(t, http.StatusOK, rec.Code, "api with a session: %s", rec.Body.String())

	sys, err := l.svcs.Orgs.System(t.Context())
	require.NoError(t, err)
	owner, err := l.svcs.Users.ByEmail(t.Context(), "root@example.com")
	require.NoError(t, err)
	exp := time.Now().Add(time.Hour)
	_, personal, err := l.svcs.APIKeys.Create(t.Context(), apikey.CreateRequest{
		OrgID: sys.ID, Kind: apikey.KindPersonal, Name: "laptop", Scopes: []string{"webhook:read"}, AllProjects: true, ExpiresAt: &exp, CreatedBy: owner.ID,
	})
	require.NoError(t, err)
	h = mcpJSON()
	h.Set("Authorization", "Bearer "+personal)
	rec = l.do(http.MethodPost, "/mcp", h, listTools)
	assert.Equal(t, http.StatusOK, rec.Code, "/mcp with a personal key")
	assert.Contains(t, rec.Body.String(), "auth_whoami")

	h = mcpJSON()
	h.Set("Cookie", cookie)
	rec = l.do(http.MethodPost, "/mcp", h, listTools)
	assert.Equal(t, http.StatusUnauthorized, rec.Code, "/mcp never accepts the session cookie")
}

// a cookie whose session is gone gets the login form, never a redirect loop.
func TestLockdown_StaleCookieNoLoop(t *testing.T) {
	l := localLockdown(t)
	stale := session.CookieName + "=" + session.Sign(l.svcs.StateSecret, "deleted-session")

	rec := l.do(http.MethodGet, "/console/o/x/projects", http.Header{"Cookie": {stale}}, "")
	require.Equal(t, http.StatusSeeOther, rec.Code)
	loc, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, "/login", loc.Path)

	rec = l.do(http.MethodGet, loc.String(), http.Header{"Cookie": {stale}}, "")
	assert.Equal(t, http.StatusOK, rec.Code, "the login form renders")
	assert.Contains(t, rec.Body.String(), "<form")

	h := connectJSON()
	h.Set("Cookie", stale)
	rec = l.do(http.MethodPost, "/api/org.v1.OrgService/ListOrgs", h, `{}`)
	assert.Equal(t, http.StatusUnauthorized, rec.Code, "the console's API call answers 401, which the SPA turns into one redirect")
}

func TestLockdown_OperatorStillTrusted(t *testing.T) {
	ctx := session.PrincipalInto(context.Background(), session.Principal{Source: session.SourceBasic, Operator: true})
	notPerson := slices.DeleteFunc(allMCPScopes(), func(s string) bool { return s == authz.PersonOnly || s == authz.StaffOnly })
	assert.Equal(t, notPerson, mcpinternal.ScopesFromContext(ctx), "an operator holds everything but the person-only and staff markers")
	assert.True(t, authz.ReachWholeOrg(ctx, uuid.New()), "an operator reaches every org")
	assert.Empty(t, mcpinternal.ScopesFromContext(context.Background()), "no Principal holds no scope")
}

func allMCPScopes() []string {
	seen := map[string]bool{}
	var out []string
	for _, perms := range permission.Table() {
		for _, s := range perms {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	slices.Sort(out)
	return out
}

func basicLockdown(t *testing.T) *lockdown {
	t.Helper()
	cfg := devLocalConfig()
	cfg.Auth = config.AuthConfig{Mode: config.AuthModeBasic, Basic: config.BasicConfig{User: "ops", Password: "basic-password"}}
	return newLockdown(t, cfg)
}

func basicAuth(user, pass string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
}

func TestLockdown_BasicMode(t *testing.T) {
	l := basicLockdown(t)

	rec := l.do(http.MethodGet, "/console/", nil, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, `Basic realm="Othra"`, rec.Header().Get("WWW-Authenticate"))

	rec = l.do(http.MethodGet, "/console/", http.Header{"Authorization": {basicAuth("ops", "basic-password")}}, "")
	assert.Equal(t, http.StatusOK, rec.Code)

	rec = l.do(http.MethodPost, "/api/org.v1.OrgService/ListOrgs", connectJSON(), `{}`)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, `Basic realm="Othra"`, rec.Header().Get("WWW-Authenticate"))

	h := connectJSON()
	h.Set("Authorization", basicAuth("ops", "basic-password"))
	rec = l.do(http.MethodPost, "/api/org.v1.OrgService/ListOrgs", h, `{}`)
	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

// SECURITY: an operator lists every org under row level security through list_org_ids and one scoped read per org.
func TestLockdown_BasicOperatorListsEveryOrg(t *testing.T) {
	l := basicLockdown(t)
	other, err := org.NewOrg("other-org", "Other", uuid.Nil)
	require.NoError(t, err)
	require.NoError(t, l.svcs.OrgStore.Save(tenant.Into(t.Context(), tenant.Context{OrgID: other.ID}), other))

	h := connectJSON()
	h.Set("Authorization", basicAuth("ops", "basic-password"))
	rec := l.do(http.MethodPost, "/api/org.v1.OrgService/ListOrgs", h, `{}`)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var got struct {
		Orgs []struct {
			ID string `json:"id"`
		} `json:"orgs"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Len(t, got.Orgs, 2)
	assert.Contains(t, rec.Body.String(), other.PublicID)
}

// SECURITY: an operator acting on another org's invite reads it in that org's scope, so row level security does not hide it.
func TestLockdown_BasicOperatorRevokesAnotherOrgsInvite(t *testing.T) {
	l := basicLockdown(t)
	other, err := org.NewOrg("other-org", "Other", uuid.Nil)
	require.NoError(t, err)
	require.NoError(t, l.svcs.OrgStore.Save(tenant.Into(t.Context(), tenant.Context{OrgID: other.ID}), other))
	c, err := l.svcs.Invites.Create(t.Context(), member.Requester{Operator: true}, other.ID, "guest@example.com", member.RoleMember)
	require.NoError(t, err)

	h := connectJSON()
	h.Set("Authorization", basicAuth("ops", "basic-password"))
	rec := l.do(http.MethodPost, "/api/invite.v1.InviteService/RevokeInvite", h,
		`{"orgId":"`+other.PublicID+`","inviteId":"`+c.Invite.PublicID+`"}`)
	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

// The basic-mode operator works in the projects of an org it is not scoped to.
func TestLockdown_BasicOperatorReachesAnotherOrgsProject(t *testing.T) {
	l := basicLockdown(t)
	ctx := t.Context()
	o := saveReachOrg(t, &apiFixture{svcs: l.svcs}, "acme-basic", "Acme")
	p, err := l.svcs.Projects.Create(ctx, project.CreateRequest{OrgID: o.ID, Slug: "side", Name: "Side"})
	require.NoError(t, err)
	header := http.Header{"Authorization": {basicAuth("ops", "basic-password")}, "Content-Type": {"application/json"}}
	id := `{"projectId":"` + p.PublicID + `"}`
	for path, body := range map[string]string{
		"/api/client.v1.ClientService/ListClients":        id,
		"/api/keys.v1.SigningKeyService/ListSigningKeys":  id,
		"/api/enduser.v1.EndUserService/ListEndUsers":     id,
		"/api/upstream.v1.UpstreamService/ListUpstreams":  id,
		"/api/project.v1.ProjectService/GetProject":       `{"id":"` + p.PublicID + `"}`,
		"/api/project.v1.ProjectService/UpdateProject":    `{"id":"` + p.PublicID + `","name":"Side two","slug":"side"}`,
		"/api/keys.v1.SigningKeyService/RotateSigningKey": id,
	} {
		rec := l.do(http.MethodPost, path, header, body)
		assert.Equal(t, http.StatusOK, rec.Code, "%s: %s", path, rec.Body)
	}
}
