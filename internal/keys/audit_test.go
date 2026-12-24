package keys

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/internal/testutil/fakes"
)

// SECURITY: every rotation an admin asks for is recorded, whichever way the new key goes live.
func TestRotate_IsRecorded(t *testing.T) {
	h := newHarness(t)
	auditor := &fakes.Auditor{}
	h.svc.uow = fakes.Transactor{}
	h.svc.WithAuditor(auditor)
	h.generate(t)
	assert.Empty(t, auditor.Events, "the first key belongs to the project's creation")

	for _, immediate := range []bool{false, true, true} {
		k, err := h.svc.Rotate(context.Background(), h.org, h.project, immediate)
		require.NoError(t, err)
		e := auditor.Last()
		assert.Equal(t, "signing_key.rotated", e.Action)
		assert.Equal(t, k.PublicID, e.TargetID)
		assert.Equal(t, h.project, e.ProjectID)
		assert.Equal(t, map[string]string{"kid": k.KID, "immediate": map[bool]string{true: "true", false: "false"}[immediate]}, e.Detail)
	}
	assert.Len(t, auditor.Events, 3)

	h.project = uuid.New()
	_, err := h.svc.Rotate(context.Background(), h.org, h.project, false)
	require.NoError(t, err)
	assert.Len(t, auditor.Events, 4, "a project without an active key")
}
