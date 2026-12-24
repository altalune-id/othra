package client_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/internal/client"
	"github.com/altalune-id/othra/internal/kernel/secret"
	"github.com/altalune-id/othra/internal/testutil/fakes"
)

// SECURITY: every client change is recorded in its own transaction, and no secret reaches the detail.
func TestService_RecordsClientChanges(t *testing.T) {
	h := newHarness(t)
	auditor := &fakes.Auditor{}
	h.svc.WithAuditor(auditor)
	ctx := context.Background()

	c := h.create(t, client.KindWeb, web())
	_, err := h.svc.Update(ctx, h.org, h.project, c.PublicID, web("https://app.example/other"))
	require.NoError(t, err)
	_, first, err := h.svc.GenerateSecret(ctx, h.org, h.project, c.PublicID)
	require.NoError(t, err)
	got, second, err := h.svc.RotateSecret(ctx, h.org, h.project, c.PublicID, secret.GraceNow)
	require.NoError(t, err)
	current, ok := got.CurrentSecret()
	require.True(t, ok)
	_, err = h.svc.RevokeSecret(ctx, h.org, h.project, c.PublicID, current.PublicID)
	require.NoError(t, err)
	require.NoError(t, h.svc.Delete(ctx, h.org, h.project, c.PublicID))

	var actions []string
	for _, e := range auditor.Events {
		actions = append(actions, e.Action)
		assert.Equal(t, h.org, e.OrgID)
		assert.Equal(t, h.project, e.ProjectID)
		assert.Equal(t, "client", e.TargetKind)
		assert.Equal(t, c.PublicID, e.TargetID)
		assert.Equal(t, "Web", e.Detail["name"])
		for _, v := range e.Detail {
			assert.NotContains(t, []string{first, second}, v)
		}
	}
	assert.Equal(t, []string{
		"client.created", "client.updated", "client.secret_created", "client.secret_rotated", "client.secret_revoked", "client.deleted",
	}, actions)
}

func TestService_AuditFailureStopsTheClientChange(t *testing.T) {
	h := newHarness(t)
	h.svc.WithAuditor(&fakes.Auditor{Err: assert.AnError})
	_, err := h.svc.Create(context.Background(), h.org, h.project, client.KindWeb, web())
	assert.ErrorIs(t, err, assert.AnError)
}
