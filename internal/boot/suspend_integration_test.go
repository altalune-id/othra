//go:build integration

package boot

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/internal/apikey"
	"github.com/altalune-id/othra/internal/auth"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/org/member"
)

func (f *apiFixture) postLoginJSON(t *testing.T, email, password string) (int, string) {
	t.Helper()
	form := url.Values{"email": {email}, "password": {password}}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, strings.TrimSuffix(f.url, "/api")+"/login", strings.NewReader(form.Encode()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(body)
}

func TestSuspended_RefusedOnEverySurface(t *testing.T) {
	f := newMCPOAuthFixture(t)
	ctx := t.Context()
	acme := f.newOrg(t, "acme-org")
	ada := f.linkedPerson(t, "sub-ada", map[*org.Org]member.Role{acme: member.RoleAdmin})
	cookie, _ := f.signInCookie(t, ada.Email)
	exp := time.Now().Add(time.Hour)
	personal := f.mintKey(t, apikey.CreateRequest{OrgID: acme.ID, Kind: apikey.KindPersonal, Scopes: []string{"webhook:read"}, AllProjects: true, CreatedBy: ada.ID, ExpiresAt: &exp})
	orgKey := f.mintKey(t, apikey.CreateRequest{OrgID: acme.ID, Kind: apikey.KindOrg, Scopes: []string{"webhook:read"}, AllProjects: true, CreatedBy: ada.ID, ExpiresAt: &exp})
	tok := f.token("sub-ada", mcpOAuthAudience, "member:read")

	_, err := f.whoami(t, "Cookie", cookie)
	require.NoError(t, err)
	_, err = f.whoami(t, "Authorization", "Bearer "+personal)
	require.NoError(t, err)
	status, _, body := f.mcpCall(t, tok, toolCall("member_list", map[string]any{"orgId": acme.PublicID}))
	require.Equal(t, http.StatusOK, status, string(body))

	require.NoError(t, f.svcs.Users.Suspend(ctx, ada.ID, time.Now()))

	status, raw := f.postLoginJSON(t, ada.Email, "quiet-forest-lamp-9")
	assert.Equal(t, http.StatusForbidden, status, raw)
	var login map[string]string
	require.NoError(t, json.Unmarshal([]byte(raw), &login))
	assert.Equal(t, "AUT008", login["code"], "local sign-in")

	_, err = f.whoami(t, "Cookie", cookie)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err), "existing session on /api")
	assert.Equal(t, "AUT008", connectCode(t, err))

	status, hdr, body := f.mcpCall(t, tok, toolCall("member_list", map[string]any{"orgId": acme.PublicID}))
	assert.Equal(t, http.StatusForbidden, status, "token on /mcp: %s", body)
	assert.Contains(t, string(body), "AUT008")
	assert.Empty(t, hdr.Get("WWW-Authenticate"))

	_, err = f.whoami(t, "Authorization", "Bearer "+personal)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err), "personal key on /api")
	assert.Equal(t, "AUT008", connectCode(t, err))

	_, err = f.whoami(t, "Authorization", "Bearer "+orgKey)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err), "the org key they made, whose secret they know")
	assert.Equal(t, "AUT008", connectCode(t, err))
}

// SECURITY: suspending ends the console session and the /p/system sign-in behind it, and a new sign-in there buys no console session.
func TestSuspended_ConsoleSignInRefused(t *testing.T) {
	f := newSignInFixture(t, func(c *config.Config) { c.Auth.SessionTTL = time.Hour })
	browser := f.signInDevice(t, "/p/system", "root@example.com")
	consoleSignIn(t, f, browser)
	ctx := t.Context()
	root, err := f.svcs.Users.ByEmail(ctx, "root@example.com")
	require.NoError(t, err)
	require.NoError(t, f.svcs.Users.Suspend(ctx, root.ID, time.Now()))
	require.NoError(t, f.svcs.Auth.RevokeAccess(ctx, root.ID))
	assertSignedOutOfSystem(t, f, browser)

	again := f.signInDevice(t, "/p/system", "root@example.com")
	start := f.do(again, http.MethodGet, "/login/oidc?return_to=/console/&login_hint=root@example.com", nil)
	granted := f.do(again, http.MethodGet, strings.TrimPrefix(start.header.Get("Location"), f.srv.URL), nil)
	refused := f.do(again, http.MethodGet, strings.TrimPrefix(granted.header.Get("Location"), f.srv.URL), nil)
	assert.Equal(t, http.StatusForbidden, refused.status, refused.body)
	assert.Contains(t, refused.body, "AUT008")
	for _, c := range refused.header.Values("Set-Cookie") {
		assert.False(t, strings.HasPrefix(c, session.CookieName+"="), c)
	}
}

// SECURITY: offline access outlives a browser session, so suspending revokes it: the access token stops on /mcp and the refresh token buys no other.
func TestSuspended_SystemGrantsStop(t *testing.T) {
	f := newMCPIssuerFixture(t)
	ctx := t.Context()
	code := f.signIn(url.Values{
		"client_id": {claudeClientID}, "redirect_uri": {claudeCallback}, "response_type": {"code"},
		"scope": {"member:read offline_access"}, "resource": {f.resource}, "state": {"st"},
		"code_challenge": {oauthChallenge}, "code_challenge_method": {"S256"},
	}, "root@example.com")
	first := f.token(url.Values{
		"grant_type": {"authorization_code"}, "code": {code}, "client_id": {claudeClientID}, "redirect_uri": {claudeCallback},
		"code_verifier": {oauthVerifier}, "resource": {f.resource},
	})
	access, _ := first["access_token"].(string)
	refresh, _ := first["refresh_token"].(string)
	require.NotEmpty(t, refresh)
	root, err := f.svcs.Users.FindByEmail(ctx, "root@example.com")
	require.NoError(t, err)
	_, err = f.svcs.Users.LinkIDP(ctx, root.ID, auth.ConsoleIssuer, f.subject(t, access))
	require.NoError(t, err)
	status, _, body := f.mcp(access, toolCall("auth_whoami", map[string]any{}))
	require.Equal(t, http.StatusOK, status, body)

	require.NoError(t, f.svcs.Users.Suspend(ctx, root.ID, time.Now()))
	require.NoError(t, f.svcs.Auth.RevokeAccess(ctx, root.ID))
	status, _, body = f.mcp(access, toolCall("auth_whoami", map[string]any{}))
	assert.Equal(t, http.StatusForbidden, status, body)
	assert.Contains(t, body, "AUT008")
	next := f.do(f.c, http.MethodPost, "/p/system/oauth2/token", url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {claudeClientID}, "resource": {f.resource},
	})
	assert.Equal(t, http.StatusBadRequest, next.status, next.body)
	assert.Contains(t, next.body, "invalid_grant")
}
