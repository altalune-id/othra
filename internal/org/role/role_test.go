package role_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/internal/org/role"
	"github.com/altalune-id/othra/scope"
)

func TestNew_RefusesWildcardAndUnknownPermission(t *testing.T) {
	org := uuid.New()
	for _, perm := range []string{"*", "webhook:*", "webhook:fly", ""} {
		_, err := role.New(org, "Viewer", "", []string{scope.WebhookRead, perm})
		ie, ok := errors.AsType[*role.InvalidPermissionError](err)
		require.True(t, ok, "%q: want an invalid permission, got %v", perm, err)
		assert.Equal(t, perm, ie.Permission)
		assert.Equal(t, apperror.CodeRoleInvalidPermission, ie.ToAppError().Code())
	}
}

func TestNew_ValidatesNameAndPermissions(t *testing.T) {
	org := uuid.New()
	r, err := role.New(org, "  Viewer ", "Reads webhooks", []string{scope.WebhookRead, scope.WebhookRead, scope.ProjectRead})
	require.NoError(t, err)
	assert.Equal(t, "Viewer", r.Name)
	assert.Equal(t, []string{scope.WebhookRead, scope.ProjectRead}, r.Permissions, "duplicates dropped, order kept")
	assert.Len(t, r.PublicID, 21)
	assert.Equal(t, org, r.OrgID)

	_, err = role.New(org, " ", "", []string{scope.WebhookRead})
	assert.Error(t, err, "blank name")
	_, err = role.New(org, strings.Repeat("a", 201), "", []string{scope.WebhookRead})
	assert.Error(t, err, "long name")
	_, err = role.New(org, "V", strings.Repeat("a", 501), []string{scope.WebhookRead})
	assert.Error(t, err, "long description")
	_, err = role.New(org, "V", "", nil)
	assert.Error(t, err, "no permission")
	_, err = role.New(uuid.Nil, "V", "", []string{scope.WebhookRead})
	assert.Error(t, err, "no org")
}

func TestEdit_ValidatesLikeNew(t *testing.T) {
	r, err := role.New(uuid.New(), "Viewer", "", []string{scope.WebhookRead})
	require.NoError(t, err)
	assert.True(t, role.IsInvalidPermissionError(r.Edit("Viewer", "", []string{"run:*"})))
	assert.Equal(t, []string{scope.WebhookRead}, r.Permissions, "a refused edit changes nothing")
	require.NoError(t, r.Edit("Reader", "d", []string{scope.ProjectRead}))
	assert.Equal(t, "Reader", r.Name)
	assert.Equal(t, []string{scope.ProjectRead}, r.Permissions)
}
