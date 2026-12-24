//go:build integration

package boot

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/internal/auth"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	"github.com/altalune-id/othra/internal/pat"
	"github.com/altalune-id/othra/internal/user"
	"github.com/altalune-id/othra/nanoid"
)

// SECURITY: suspending a console person stops their /p/system personal tokens; a tenant's end user with the same subject is another person and keeps theirs.
func TestPatSubjects_SuspensionStopsOnlyTheConsolePerson(t *testing.T) {
	f := newAPIFixture(t)
	s := seedReach(t, f)
	ctx := t.Context()
	var system, tenantProject pat.Project
	require.NoError(t, f.db.QueryRowContext(ctx, `SELECT p.org_id, p.id FROM projects p WHERE p.issuer_handle = 'system'`).Scan(&system.OrgID, &system.ID))
	require.NoError(t, f.db.QueryRowContext(ctx, `SELECT org_id, id FROM projects WHERE public_id = $1`, s.pub.project).Scan(&tenantProject.OrgID, &tenantProject.ID))
	addEndUser := func(p pat.Project, email string) (uuid.UUID, string) {
		id, subject := uuid.New(), nanoid.MustNew(21)
		_, err := f.db.ExecContext(ctx, `INSERT INTO end_users (id, public_id, org_id, project_id, email, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, now(), now())`, id, subject, p.OrgID, p.ID, email)
		require.NoError(t, err)
		return id, subject
	}
	subjects := patSubjects{endUsers: f.svcs.EndUsers, projects: f.svcs.Projects, users: f.svcs.Users}
	for name, tc := range map[string]struct {
		project pat.Project
		stops   bool
	}{
		"console": {system, true},
		"tenant":  {tenantProject, false},
	} {
		t.Run(name, func(t *testing.T) {
			endUser, subject := addEndUser(tc.project, name+"-ada@example.com")
			person, err := f.svcs.Users.Create(ctx, user.CreateRequest{Email: name + "-ada@example.com", Name: "Ada", Password: "quiet-forest-lamp-9"})
			require.NoError(t, err)
			linked, err := f.svcs.Users.LinkIDP(ctx, person.ID, auth.ConsoleIssuer, subject)
			require.NoError(t, err)
			require.True(t, linked)
			scoped := tenant.Into(ctx, tenant.Context{OrgID: tc.project.OrgID, ProjectID: tc.project.ID})
			got, err := subjects.Subject(scoped, tc.project, endUser)
			require.NoError(t, err)
			assert.Equal(t, subject, got)

			require.NoError(t, f.svcs.Users.Suspend(ctx, person.ID, time.Now()))
			got, err = subjects.Subject(scoped, tc.project, endUser)
			require.NoError(t, err)
			if tc.stops {
				assert.Empty(t, got)
			} else {
				assert.Equal(t, subject, got)
			}
		})
	}
}
