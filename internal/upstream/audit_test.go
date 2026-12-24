package upstream

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/internal/testutil/fakes"
)

// SECURITY: every upstream change is recorded, and its client secret never reaches the detail.
func TestService_RecordsUpstreamChanges(t *testing.T) {
	h := newHarness(t)
	auditor := &fakes.Auditor{}
	h.svc.uow = fakes.Transactor{}
	h.svc.WithAuditor(auditor)
	ctx := context.Background()

	u := h.create(t)
	_, err := h.svc.Update(ctx, h.org, h.project, u.PublicID, "456.apps.googleusercontent.com", "GOCSPX-next")
	require.NoError(t, err)
	assert.Equal(t, "true", auditor.Last().Detail["secret_changed"])
	_, err = h.svc.SetEnabled(ctx, h.org, h.project, u.PublicID, false)
	require.NoError(t, err)
	assert.Equal(t, "false", auditor.Last().Detail["enabled"])
	require.NoError(t, h.svc.Delete(ctx, h.org, h.project, u.PublicID))

	var actions []string
	for _, e := range auditor.Events {
		actions = append(actions, e.Action)
		assert.Equal(t, h.org, e.OrgID)
		assert.Equal(t, h.project, e.ProjectID)
		assert.Equal(t, u.PublicID, e.TargetID)
		for _, v := range e.Detail {
			assert.NotContains(t, v, "GOCSPX")
		}
	}
	assert.Equal(t, []string{"upstream.created", "upstream.updated", "upstream.enabled_set", "upstream.deleted"}, actions)
}
