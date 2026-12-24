package boot

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/internal/consent"
	"github.com/altalune-id/othra/internal/enduser"
	"github.com/altalune-id/othra/internal/federation"
	"github.com/altalune-id/othra/internal/kernel"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	mcpinternal "github.com/altalune-id/othra/internal/mcp"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/pat"
	"github.com/altalune-id/othra/internal/testutil/fakes"
	"github.com/altalune-id/othra/internal/upstream"
	"github.com/altalune-id/othra/mailer"
	rootmcp "github.com/altalune-id/othra/mcp"
	"github.com/altalune-id/othra/scope"
)

func stdioOrgs(store *fakes.OrgStore) *org.Service {
	return org.NewService(store, fakes.Transactor{}, fakes.NoMemberRoles{}, nil, nil)
}

func TestStdioOrg(t *testing.T) {
	a := &org.Org{ID: uuid.New(), PublicID: "org_aaa"}
	b := &org.Org{ID: uuid.New(), PublicID: "org_bbb"}

	t.Run("none", func(t *testing.T) {
		_, err := stdioOrg(t.Context(), stdioOrgs(&fakes.OrgStore{}), "")
		require.True(t, IsStdioNoOrgError(err), "got %v", err)
		ae, ok := apperror.AsAppError(err)
		require.True(t, ok)
		assert.Equal(t, apperror.CodeInstallRequired, ae.Code())
	})
	t.Run("the only org is picked", func(t *testing.T) {
		o, err := stdioOrg(t.Context(), stdioOrgs(&fakes.OrgStore{Orgs: []*org.Org{a}}), "")
		require.NoError(t, err)
		assert.Equal(t, a.ID, o.ID)
	})
	t.Run("several orgs need a choice", func(t *testing.T) {
		_, err := stdioOrg(t.Context(), stdioOrgs(&fakes.OrgStore{Orgs: []*org.Org{b, a}}), " ")
		choice, ok := err.(*StdioOrgChoiceError) //nolint:errorlint // the concrete type is the contract here.
		require.True(t, ok, "got %v", err)
		assert.Equal(t, []string{"org_aaa", "org_bbb"}, choice.IDs)
		assert.Contains(t, err.Error(), "--org-id")
		ae, ok := apperror.AsAppError(err)
		require.True(t, ok)
		assert.Equal(t, apperror.CodeValidation, ae.Code())
	})
	t.Run("the chosen org", func(t *testing.T) {
		o, err := stdioOrg(t.Context(), stdioOrgs(&fakes.OrgStore{Orgs: []*org.Org{a, b}, Org: b}), " org_bbb ")
		require.NoError(t, err)
		assert.Equal(t, b.ID, o.ID)
	})
	t.Run("an unknown org", func(t *testing.T) {
		_, err := stdioOrg(t.Context(), stdioOrgs(&fakes.OrgStore{Orgs: []*org.Org{a}, Org: a}), "org_nope")
		assert.True(t, org.IsNotFoundError(err), "got %v", err)
	})
}

// SECURITY: stdio serves exactly the allowlist: setup and read tools, nothing that sends, calls out, changes trust, deletes or returns a secret.
func TestStdioRegistry_ServesOnlyTheAllowlist(t *testing.T) {
	svcs := &Services{
		Orgs: stdioOrgs(&fakes.OrgStore{}), Upstreams: &upstream.Service{}, EndUsers: &enduser.Service{},
		Federation: &federation.Service{}, Consents: &consent.Service{}, PersonalTokens: &pat.Service{},
	}
	full := mcpRegistry(svcs)
	for _, name := range stdioTools() {
		spec, ok := full.Spec(name)
		require.True(t, ok, "%s is on the allowlist but not registered", name)
		assert.False(t, spec.Destructive, name)
		assert.False(t, spec.AppOnly, name)
	}

	got := stdioRegistry(full).Names()
	assert.Equal(t, []string{
		"auth_whoami",
		"client_get", "client_list",
		"end_user_get", "end_user_list",
		"member_list",
		"org_get", "org_list",
		"project_create", "project_get", "project_list",
		"resource_server_get", "resource_server_link_list", "resource_server_list",
		"signing_key_list",
		"upstream_get", "upstream_list",
		"webhook_deliveries", "webhook_list",
	}, got)
	for _, never := range []string{
		"client_create", "client_update", "client_delete", "end_user_session_revoke", "end_user_token_revoke",
		"member_invite", "org_create", "resource_server_create", "resource_server_link_create", "resource_server_verify",
		"signing_key_rotate", "upstream_set_enabled", "upstream_delete", "webhook_create", "webhook_retry_failed",
	} {
		assert.NotContains(t, got, never)
	}
}

func TestRunMCP_ActsAsTheSystemOfOneOrg(t *testing.T) {
	type seen struct {
		p   session.Principal
		org uuid.UUID
	}
	got := make(chan seen, 1)
	reg := rootmcp.NewRegistry()
	reg.Register(rootmcp.ToolSpec{Name: "probe", Scopes: []string{scope.WebhookRead}, Handler: func(ctx context.Context, _ json.RawMessage) (json.RawMessage, error) {
		tc := tenant.Peek(ctx)
		got <- seen{p: session.PrincipalFrom(ctx), org: tc.OrgID}
		return json.RawMessage(`{}`), nil
	}}, nil)
	srv := rootmcp.NewServer(rootmcp.WithRegistry(reg), rootmcp.WithScopes(mcpinternal.ScopesFromContext))
	orgID := uuid.New()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	clientT, serverT := sdkmcp.NewInMemoryTransports()
	go func() { _ = runMCP(ctx, srv, serverT, session.System(orgID)) }()
	cs, err := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "t", Version: "v0"}, nil).Connect(ctx, clientT, nil)
	require.NoError(t, err)
	defer func() { _ = cs.Close() }()

	res, err := cs.CallTool(ctx, &sdkmcp.CallToolParams{Name: "probe"})
	require.NoError(t, err)
	require.False(t, res.IsError, "%+v", res.Content)
	s := <-got
	assert.Equal(t, session.System(orgID), s.p)
	assert.Equal(t, orgID, s.org)
}

func TestApp_RunMCPRefusesWithoutAnOrg(t *testing.T) {
	var logs bytes.Buffer
	app := &App{
		Kernel:   kernel.Kernel{Log: slog.New(slog.NewTextHandler(&logs, nil))},
		Services: &Services{Orgs: stdioOrgs(&fakes.OrgStore{})},
	}
	err := app.RunMCP(t.Context(), "")
	assert.True(t, IsStdioNoOrgError(err), "got %v", err)
	assert.NotContains(t, logs.String(), "serving")
}

func TestWithMailOutput(t *testing.T) {
	var buf bytes.Buffer
	o := newOptions()
	WithMailOutput(&buf)(o)
	assert.Same(t, &buf, o.mailOutput)
}

// SECURITY: with mail.driver console, the stdio process prints mail to the writer it was given, never to stdout.
func TestBuildMailer_ConsoleWritesToTheMailOutput(t *testing.T) {
	var buf bytes.Buffer
	m, err := buildMailer(config.Config{Mail: config.MailConfig{Driver: config.MailDriverConsole, From: "noreply@example.com"}}, &buf)
	require.NoError(t, err)
	require.NoError(t, m.Send(t.Context(), mailMessage()))
	assert.Contains(t, buf.String(), "Subject: hello")
}

func mailMessage() mailer.Message {
	return mailer.Message{To: "a@example.com", Subject: "hello", TextBody: "hi"}
}
