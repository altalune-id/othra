//go:build integration

package boot

import (
	"cmp"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/internal/kernel/authz"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/org/member"
	rootmcp "github.com/altalune-id/othra/mcp"
	"github.com/altalune-id/othra/scope"
)

// NOTE: the seed holds nothing these tools can end; each code is answered only after the reach check passed.
var unexercisedTools = map[string]string{
	"end_user_app_disconnect": "ACC003",
	"end_user_session_revoke": "ACC002",
	"end_user_token_revoke":   "ACC004",
}

var lastTools = map[string]int{"resource_server_link_delete": 3, "client_delete": 4, "resource_server_delete": 4, "upstream_delete": 4}

type orgTool struct {
	name  string
	props []string
	weak  bool
}

func adminTokenTools(t *testing.T, f *apiFixture, bearer string) []orgTool {
	t.Helper()
	status, _, body := f.mcpCall(t, bearer, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	require.Equal(t, http.StatusOK, status, string(body))
	var list struct {
		Result struct {
			Tools []struct {
				Name        string `json:"name"`
				InputSchema struct {
					Properties map[string]any `json:"properties"`
				} `json:"inputSchema"`
			} `json:"tools"`
		} `json:"result"`
	}
	require.NoError(t, json.Unmarshal(body, &list))
	listed := map[string][]string{}
	for _, tool := range list.Result.Tools {
		listed[tool.Name] = slices.Collect(maps.Keys(tool.InputSchema.Properties))
	}
	reg := mcpRegistry(f.svcs)
	weak, strong := member.BuiltinPermissions(member.RoleMember), member.BuiltinPermissions(member.RoleAdmin)
	grants := func(role []string, perms []string) bool {
		return !slices.ContainsFunc(perms, func(p string) bool { return !scope.Grants(role, p) || !scope.Holds(p, scope.HolderPerson) })
	}
	var tools []orgTool
	specs := map[string]rootmcp.ToolSpec{}
	for _, name := range reg.Names() {
		spec, _ := reg.Spec(name)
		perms := slices.DeleteFunc(slices.Clone(spec.Scopes), func(p string) bool { return p == authz.AnyAuthenticated || p == authz.PersonOnly })
		if spec.AppOnly || len(perms) == 0 || !grants(strong, perms) {
			continue
		}
		props, ok := listed[name]
		require.True(t, ok, "%s is callable in an admin's org but missing from tools/list", name)
		specs[name] = spec
		tools = append(tools, orgTool{name: name, props: props, weak: grants(weak, perms)})
	}
	rank := func(name string) int {
		if r, ok := lastTools[name]; ok {
			return r
		}
		switch spec := specs[name]; {
		case spec.Destructive:
			return 2
		case spec.Mutation:
			return 1
		}
		return 0
	}
	slices.SortFunc(tools, func(a, b orgTool) int {
		return cmp.Or(cmp.Compare(rank(a.name), rank(b.name)), strings.Compare(a.name, b.name))
	})
	return tools
}

func (ids reachIDs) callArgs(tool string, props []string) map[string]any {
	args := ids.toolArgs(tool, props)
	extra := map[string]map[string]any{
		"resource_server_create":      {"identifier": "https://probe.invalid", "scopes": []string{scope.WebhookRead}},
		"resource_server_update":      {"scopes": []string{scope.WebhookRead}},
		"resource_server_link_create": {"scopes": []string{scope.WebhookRead}},
		"resource_server_link_update": {"scopes": []string{scope.WebhookRead}},
		"end_user_session_revoke":     {"sessionId": "prbeprbeprbeprbeprbe4"},
		"end_user_token_revoke":       {"tokenId": "prbeprbeprbeprbeprbe5"},
	}
	maps.Copy(args, extra[tool])
	if tool == "resource_server_link_list" {
		delete(args, "resourceServerId")
	}
	return args
}

func tokenScopes() []string {
	return slices.DeleteFunc(scope.Names(), func(n string) bool { return !scope.Holds(n, scope.HolderPerson) })
}

// SECURITY: a token in two orgs acts in each with the grant held there, whichever org is the default.
func TestMCP_TokenInTwoOrgsIsCheckedPerOrg(t *testing.T) {
	for name, roles := range map[string]struct{ first, second member.Role }{
		"default org weaker":   {member.RoleMember, member.RoleAdmin},
		"default org stronger": {member.RoleAdmin, member.RoleMember},
	} {
		t.Run(name, func(t *testing.T) {
			f := newMCPOAuthFixture(t)
			a, b := saveReachOrg(t, f.apiFixture, "org-a", "Org A"), saveReachOrg(t, f.apiFixture, "org-b", "Org B")
			sa, sb := seedTenantRows(t, f.apiFixture, a, "a"), seedTenantRows(t, f.apiFixture, b, "b")
			ada := f.linkedPerson(t, "sub-ada", map[*org.Org]member.Role{a: roles.first})
			_, err := f.svcs.Members.Add(t.Context(), b.ID, ada.ID, roles.second)
			require.NoError(t, err)
			tok := f.token("sub-ada", mcpOAuthAudience, tokenScopes()...)
			call := func(tool orgTool, ids reachIDs) (bool, apperror.Kind, string) {
				status, _, body := f.mcpCall(t, tok, toolCall(tool.name, ids.callArgs(tool.name, tool.props)))
				require.Equal(t, http.StatusOK, status, "%s: %s", tool.name, body)
				if !strings.Contains(string(body), `"isError":true`) {
					return true, apperror.KindUnknown, string(body)
				}
				var res struct {
					Result struct {
						Content []struct {
							Text string `json:"text"`
						} `json:"content"`
					} `json:"result"`
				}
				require.NoError(t, json.Unmarshal(body, &res))
				require.NotEmpty(t, res.Result.Content, string(body))
				var payload rootmcp.ErrorPayload
				require.NoError(t, json.Unmarshal([]byte(res.Result.Content[0].Text), &payload))
				return false, apperror.KindOf(apperror.Code(payload.Code)), string(body)
			}
			tools := adminTokenTools(t, f.apiFixture, tok)
			for name := range unexercisedTools {
				require.True(t, slices.ContainsFunc(tools, func(tool orgTool) bool { return tool.name == name }), "unexercisedTools names %s, which is not a tool", name)
			}
			weaker := sa
			if roles.first == member.RoleAdmin {
				weaker = sb
			}

			before := weaker.snapshot(t, f.apiFixture)
			refused := 0
			for _, tool := range tools {
				if tool.weak {
					continue
				}
				ok, kind, body := call(tool, weaker.pub)
				assert.False(t, ok, "%s acted in the org where the person is a member: %s", tool.name, body)
				assert.Contains(t, []apperror.Kind{apperror.KindNotFound, apperror.KindForbidden}, kind, "%s must be refused by reach: %s", tool.name, body)
				refused++
			}
			require.NotZero(t, refused)
			assert.Equal(t, before, weaker.snapshot(t, f.apiFixture), "the member's org is unchanged")

			for _, tool := range tools {
				if tool.weak == (roles.first == member.RoleMember) {
					continue
				}
				ok, _, body := call(tool, sb.pub)
				code, unexercised := unexercisedTools[tool.name]
				if !unexercised {
					assert.True(t, ok, "%s failed in the org that grants it: %s", tool.name, body)
					continue
				}
				assert.Contains(t, body, code, "%s must fail after the reach check", tool.name)
			}
		})
	}
}
