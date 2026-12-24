//go:build integration

package boot

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apikeyv1connect "github.com/altalune-id/othra/gen/go/apikey/v1/apikeyv1connect"
	authv1connect "github.com/altalune-id/othra/gen/go/auth/v1/authv1connect"
	invitev1connect "github.com/altalune-id/othra/gen/go/invite/v1/invitev1connect"
	memberv1connect "github.com/altalune-id/othra/gen/go/member/v1/memberv1connect"
	orgv1connect "github.com/altalune-id/othra/gen/go/org/v1/orgv1connect"
	projectv1connect "github.com/altalune-id/othra/gen/go/project/v1/projectv1connect"
	webhookv1connect "github.com/altalune-id/othra/gen/go/webhook/v1/webhookv1connect"
	"github.com/altalune-id/othra/internal/admin"
	"github.com/altalune-id/othra/internal/apiclient"
	"github.com/altalune-id/othra/internal/apikey"
	"github.com/altalune-id/othra/internal/auth"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/org/invite"
	"github.com/altalune-id/othra/internal/org/member"
	"github.com/altalune-id/othra/internal/project"
	"github.com/altalune-id/othra/internal/webhook"
)

func cliRoot(c *apiclient.Client) *cobra.Command {
	root := &cobra.Command{Use: "othra", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().String("output", "", "")
	for _, g := range []string{"tenancy", "domain", "auth"} {
		root.AddGroup(&cobra.Group{ID: g, Title: g})
	}
	root.AddCommand(
		org.NewCmd(func(*cobra.Command) (orgv1connect.OrgServiceClient, error) { return c.Org, nil }),
		project.NewCmd(func(*cobra.Command) (projectv1connect.ProjectServiceClient, error) { return c.Projects, nil }),
		apikey.NewCmd(func(*cobra.Command) (apikeyv1connect.APIKeyServiceClient, error) { return c.APIKeys, nil }),
		webhook.NewCmd(func(*cobra.Command) (webhookv1connect.WebhookServiceClient, error) { return c.Webhooks, nil }),
		member.NewCmd(func(*cobra.Command) (memberv1connect.MemberServiceClient, error) { return c.Members, nil }),
		invite.NewCmd(func(*cobra.Command) (invitev1connect.InviteServiceClient, error) { return c.Invites, nil }),
		auth.NewCmd(nil, func(*cobra.Command) (authv1connect.AuthServiceClient, bool, error) { return c.Auth, false, nil }, nil),
	)
	return root
}

// every command group's JSON output holds public ids only.
func TestCLI_JSONHoldsNoUUID(t *testing.T) {
	f := newAPIFixture(t)
	s := seedReach(t, f)
	cookie, _, _ := f.personCookieIn(t, s.orgB, "b-owner@example.com", member.RoleOwner)
	c := apiclient.New(strings.TrimSuffix(f.url, "/api"), apiclient.Credential{Session: strings.TrimPrefix(cookie, session.CookieName+"=")})
	scope := []string{"--org-id", s.pub.org, "--project-id", s.pub.project}
	commands := [][]string{
		{"org", "list"},
		{"org", "get", s.pub.org},
		{"project", "list", "--org-id", s.pub.org},
		{"project", "get", s.pub.project},
		{"apikey", "create", "--org-id", s.pub.org, "--name", "probe", "--scopes", "webhook:read", "--all-projects"},
		{"apikey", "list", "--org-id", s.pub.org},
		append([]string{"webhook", "list"}, scope...),
		append([]string{"webhook", "get", s.pub.webhook}, scope...),
		append([]string{"webhook", "deliveries", s.pub.webhook}, scope...),
		append([]string{"webhook", "attempts", s.pub.webhook, s.pub.delivery}, scope...),
		{"member", "list", "--org-id", s.pub.org},
		{"invite", "list", "--org-id", s.pub.org},
		{"auth", "whoami"},
	}
	for _, args := range commands {
		buf := new(bytes.Buffer)
		root := cliRoot(c)
		root.SetOut(buf)
		root.SetErr(buf)
		root.SetArgs(append(args, "--output", "json"))
		require.NoError(t, root.ExecuteContext(t.Context()), "%v: %s", args, buf.String())
		assert.NotEmpty(t, strings.TrimSpace(buf.String()), "%v", args)
		assert.Empty(t, uuidShaped.FindAllString(buf.String(), -1), "%v printed a UUID: %s", args, buf.String())
	}

	adm := f.svcs.Admin
	for _, o := range []struct {
		target admin.Target
		key    string
	}{
		{admin.Target{OrgID: s.pub.org}, "org.projects"},
		{admin.Target{UserID: f.owner.PublicID}, "user.orgs_joined"},
	} {
		_, _, err := adm.SetLimit(t.Context(), o.target, o.key, 9)
		require.NoError(t, err)
	}
	buf := new(bytes.Buffer)
	root := &cobra.Command{Use: "othra", SilenceUsage: true, SilenceErrors: true}
	root.PersistentFlags().String("output", "", "")
	root.AddCommand(admin.NewLimitsCmd(adm.ListLimits, adm.SetLimit, adm.UnsetLimit))
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"limits", "list", "--output", "json"})
	require.NoError(t, root.ExecuteContext(t.Context()), buf.String())
	assert.Contains(t, buf.String(), s.pub.org, "an org override names the org")
	assert.Empty(t, uuidShaped.FindAllString(buf.String(), -1), "admin limits list printed a UUID: %s", buf.String())
}

// SECURITY: staff reach org B only in a support session, which reads B's public ids through the lookup functions and never writes.
func TestCLI_StaffReadsAnotherOrgOnlyInSupport(t *testing.T) {
	f := newCloudAPIFixture(t)
	s := seedReach(t, f)
	staff := f.sessionOf(t, f.ownerPrincipal(t))
	c := apiclient.New(strings.TrimSuffix(f.url, "/api"), apiclient.Credential{Session: strings.TrimPrefix(staff.cookie, session.CookieName+"=")})
	run := func(args ...string) (string, error) {
		buf := new(bytes.Buffer)
		root := cliRoot(c)
		root.SetOut(buf)
		root.SetErr(buf)
		root.SetArgs(append(args, "--output", "json"))
		err := root.ExecuteContext(t.Context())
		return buf.String(), err
	}
	_, err := run("org", "get", s.pub.org)
	require.Error(t, err, "outside support staff do not reach org B")

	f.enterSupport(t, staff, s.pub.org)
	who, err := f.whoami(t, "Cookie", staff.cookie)
	require.NoError(t, err)
	require.False(t, who.GetOperator())
	require.Equal(t, s.pub.org, who.GetActiveOrgId())
	out, err := run("webhook", "create", "--org-id", s.pub.org, "--project-id", s.pub.project, "--url", "https://example.com/new", "--events", "invite.created")
	require.Error(t, err, "support is read-only: %s", out)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"org", "get", s.pub.org}, s.pub.org},
		{[]string{"project", "get", s.pub.project}, s.pub.project},
		{[]string{"project", "list", "--org-id", s.pub.org}, s.pub.otherProject},
		{[]string{"webhook", "get", s.pub.webhook, "--org-id", s.pub.org, "--project-id", s.pub.project}, s.pub.webhook},
		{[]string{"webhook", "list", "--org-id", s.pub.org, "--project-id", s.pub.project}, s.pub.webhook},
	} {
		out, err := run(tc.args...)
		require.NoError(t, err, "%v: %s", tc.args, out)
		assert.Contains(t, out, tc.want, "%v", tc.args)
	}
}
