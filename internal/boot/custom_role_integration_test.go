//go:build integration

package boot

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/org/member"
	"github.com/altalune-id/othra/internal/org/role"
	"github.com/altalune-id/othra/scope"
)

// SECURITY: a token reads the custom role held in the org it acts in, never the default org's built-in grant.
func TestMCP_TokenCustomRoleActsOnlyInItsOrg(t *testing.T) {
	f := newMCPOAuthFixture(t)
	ctx := t.Context()
	a, b := saveReachOrg(t, f.apiFixture, "org-a", "Org A"), saveReachOrg(t, f.apiFixture, "org-b", "Org B")
	sa, sb := seedTenantRows(t, f.apiFixture, a, "a"), seedTenantRows(t, f.apiFixture, b, "b")
	ada := f.linkedPerson(t, "sub-ada", map[*org.Org]member.Role{a: member.RoleAdmin})
	watcher, err := f.svcs.Roles.Create(ctx, member.Requester{Operator: true}, b.ID, role.Input{
		Name: "Webhook watcher", Permissions: []string{scope.OrgRead, scope.ProjectRead, scope.WebhookRead},
	})
	require.NoError(t, err)
	_, err = f.svcs.Members.AddFromInvite(ctx, b.ID, ada.ID, member.RoleCustom, watcher.ID)
	require.NoError(t, err)
	tok := f.token("sub-ada", mcpOAuthAudience, tokenScopes()...)
	call := func(tool string, args map[string]any) string {
		status, _, body := f.mcpCall(t, tok, toolCall(tool, args))
		require.Equal(t, http.StatusOK, status, string(body))
		return string(body)
	}
	create := func(ids reachIDs) string {
		return call("webhook_create", map[string]any{
			"orgId": ids.org, "projectId": ids.project, "url": "https://example.com/new", "eventTypes": []string{"invite.created"},
		})
	}
	before := sb.snapshot(t, f.apiFixture)
	refused := create(sb.pub)
	assert.Contains(t, refused, `"isError":true`)
	assert.Contains(t, refused, string(apperror.CodeWebhookNotFound), "org B's custom role lacks webhook:write, so the org is out of reach for it")
	assert.Equal(t, before, sb.snapshot(t, f.apiFixture))
	assert.NotContains(t, call("webhook_list", map[string]any{"orgId": sb.pub.org, "projectId": sb.pub.project}), `"isError":true`)
	assert.NotContains(t, create(sa.pub), `"isError":true`, "the admin grant of org A allows it there")
}
