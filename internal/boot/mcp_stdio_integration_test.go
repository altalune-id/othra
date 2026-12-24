//go:build integration

package boot

import (
	"context"
	"maps"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/internal/controlplane"
	"github.com/altalune-id/othra/internal/kernel/session"
)

// SECURITY: under forced row level security, stdio answers every project-scoped tool of its own org and none of another org's.
func TestStdio_ServesItsOrgUnderRowLevelSecurity(t *testing.T) {
	f := newAPIFixture(t)
	s := seedReach(t, f)
	var err error
	f.svcs.Validator, err = controlplane.NewValidator()
	require.NoError(t, err)

	own := stdioClient(t, f, session.System(s.orgB))
	org := map[string]any{"orgId": s.pub.org}
	project := map[string]any{"projectId": s.pub.project}
	with := func(base map[string]any, key, value string) map[string]any {
		out := map[string]any{key: value}
		maps.Copy(out, base)
		return out
	}
	hooks := with(project, "orgId", s.pub.org)
	calls := map[string]map[string]any{
		"auth_whoami":               {},
		"org_list":                  {},
		"org_get":                   {"id": s.pub.org},
		"member_list":               org,
		"project_list":              org,
		"project_get":               {"id": s.pub.project},
		"client_list":               project,
		"client_get":                with(project, "clientId", s.pub.client),
		"end_user_list":             project,
		"end_user_get":              with(project, "endUserId", s.pub.endUser),
		"resource_server_list":      project,
		"resource_server_get":       with(project, "resourceServerId", s.pub.resourceServer),
		"resource_server_link_list": with(project, "resourceServerId", s.pub.resourceServer),
		"signing_key_list":          project,
		"upstream_list":             project,
		"upstream_get":              with(project, "upstreamId", s.pub.upstream),
		"webhook_list":              hooks,
		"webhook_deliveries":        with(hooks, "id", s.pub.webhook),
		"project_create":            with(org, "name", "Made over stdio"),
	}
	for _, name := range stdioTools() {
		args, ok := calls[name]
		require.True(t, ok, "%s has no call here", name)
		res, err := own.CallTool(t.Context(), &sdkmcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err, name)
		assert.False(t, res.IsError, "%s: %+v", name, res.StructuredContent)
	}

	other := stdioClient(t, f, session.System(s.orgA))
	for _, name := range stdioTools() {
		if name == "auth_whoami" || name == "org_list" {
			continue
		}
		res, err := other.CallTool(t.Context(), &sdkmcp.CallToolParams{Name: name, Arguments: calls[name]})
		require.NoError(t, err, name)
		assert.True(t, res.IsError, "%s reached another org", name)
	}
}

func stdioClient(t *testing.T, f *apiFixture, p session.Principal) *sdkmcp.ClientSession {
	t.Helper()
	srv := newMCPServer(config.MCPConfig{}, stdioRegistry(mcpRegistry(f.svcs)), testLogger())
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	clientT, serverT := sdkmcp.NewInMemoryTransports()
	go func() { _ = runMCP(ctx, srv, serverT, p) }()
	cs, err := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "t", Version: "v0"}, nil).Connect(ctx, clientT, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}
