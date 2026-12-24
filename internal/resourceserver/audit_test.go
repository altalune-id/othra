package resourceserver

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/internal/kernel/secret"
	"github.com/altalune-id/othra/internal/testutil/fakes"
)

// SECURITY: every admin change to a resource server is recorded, and no introspection secret reaches the detail.
func TestService_RecordsResourceServerChanges(t *testing.T) {
	h := newHarness(t, true)
	auditor := &fakes.Auditor{}
	h.svc.uow = fakes.Transactor{}
	h.svc.WithAuditor(auditor)
	ctx := context.Background()
	c := ClientRef{ID: uuid.New(), PublicID: "cl-1", Name: "Web"}
	h.clients.byPublic[c.PublicID] = c

	r := h.create(t, "https://api.example.com")
	id := r.PublicID
	steps := []struct {
		action string
		run    func() error
	}{
		{"resource_server.updated", func() error {
			_, err := h.svc.Update(ctx, h.org, h.project, id, "API", []string{"read", "write"}, nil)
			return err
		}},
		{"resource_server.verified", func() error { _, _, err := h.svc.Verify(ctx, h.org, h.project, id); return err }},
		{"resource_server.trust_set", func() error {
			_, err := h.svc.SetTrust(ctx, h.org, h.project, id, true, h.person)
			return err
		}},
		{"resource_server.link_set", func() error {
			_, err := h.svc.LinkClient(ctx, h.org, h.project, c.PublicID, id, []string{"read"})
			return err
		}},
		{"resource_server.link_set", func() error {
			_, err := h.svc.UpdateLink(ctx, h.org, h.project, c.PublicID, id, []string{"write"})
			return err
		}},
		{"resource_server.link_removed", func() error { return h.svc.UnlinkClient(ctx, h.org, h.project, c.PublicID, id) }},
		{"resource_server.admission_set", func() error {
			_, err := h.svc.SetAdmission(ctx, h.org, h.project, id, Admission{Accept: true, Hosts: []string{"claude.ai"}})
			return err
		}},
	}
	want := []string{"resource_server.created"}
	for _, s := range steps {
		require.NoError(t, s.run(), s.action)
		want = append(want, s.action)
	}
	_, first, err := h.svc.GenerateIntrospectionSecret(ctx, h.org, h.project, id)
	require.NoError(t, err)
	_, err = h.svc.SetPersonalTokenAccess(ctx, h.org, h.project, id, true)
	require.NoError(t, err)
	got, second, err := h.svc.RotateIntrospectionSecret(ctx, h.org, h.project, id, secret.GraceNow)
	require.NoError(t, err)
	current, ok := got.CurrentIntrospectionSecret()
	require.True(t, ok)
	_, err = h.svc.RevokeIntrospectionSecret(ctx, h.org, h.project, id, current.PublicID)
	require.NoError(t, err)
	require.NoError(t, h.svc.Delete(ctx, h.org, h.project, id))
	want = append(want, "resource_server.secret_created", "resource_server.personal_tokens_set", "resource_server.secret_rotated",
		"resource_server.secret_revoked", "resource_server.deleted")

	var actions []string
	for _, e := range auditor.Events {
		actions = append(actions, e.Action)
		assert.Equal(t, h.org, e.OrgID)
		assert.Equal(t, h.project, e.ProjectID)
		assert.Equal(t, id, e.TargetID)
		assert.Equal(t, "https://api.example.com", e.Detail["identifier"])
		for _, v := range e.Detail {
			assert.NotContains(t, []string{first, second}, v)
		}
	}
	assert.Equal(t, want, actions)
}
