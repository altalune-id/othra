//go:build integration

package boot

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/internal/org/member"
)

// SECURITY: console writes in every domain that decides who signs in or what a token may do leave a row naming the person, and no row holds a secret.
func TestAudit_ConsoleSecurityWritesAreRecorded(t *testing.T) {
	f := newAPIFixture(t)
	s := seedReach(t, f)
	cookie, _, ownerID := f.personCookieIn(t, s.orgB, "b-owner@example.com", member.RoleOwner)
	browser := uuid.New()
	_, err := f.db.ExecContext(t.Context(), `INSERT INTO browser_sessions (id, org_id, project_id, secret_hash, created_at, last_seen_at, absolute_expires_at)
		VALUES ($1, $2, $3, repeat('a', 64), now(), now(), now() + interval '1 day')`, browser, s.orgB, s.uuids.project)
	require.NoError(t, err)
	_, err = f.db.ExecContext(t.Context(), `INSERT INTO user_sessions (id, public_id, org_id, project_id, browser_session_id, end_user_id, method, auth_time, selected_at, created_at, last_seen_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'magic_link', now(), now(), now(), now())`, uuid.New(), probeStrings["session_id"], s.orgB, s.uuids.project, browser, s.uuids.endUser)
	require.NoError(t, err)
	for _, proc := range reachOrder() {
		method, msg, _ := s.request(t, proc)
		fillProbe(msg)
		_, _ = f.callForResponse(t, proc, method, msg, "Cookie", cookie)
	}

	rows, err := f.db.QueryContext(t.Context(),
		`SELECT action, detail::text FROM audit_events WHERE org_id = $1 AND actor_kind = 'user' AND actor_id = $2`, s.orgB, ownerID)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	actions := map[string]bool{}
	for rows.Next() {
		var action, detail string
		require.NoError(t, rows.Scan(&action, &detail))
		actions[action] = true
		for _, secret := range []string{"probe-secret", "othra_"} {
			assert.False(t, strings.Contains(detail, secret), "%s holds a secret: %s", action, detail)
		}
	}
	require.NoError(t, rows.Err())
	for _, want := range []string{
		"client.created", "client.deleted", "resource_server.created", "resource_server.deleted", "upstream.deleted",
		"signing_key.rotated", "end_user.session_revoked",
	} {
		assert.True(t, actions[want], "%s left no row; recorded %v", want, actions)
	}
}
