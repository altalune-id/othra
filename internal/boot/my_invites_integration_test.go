//go:build integration

package boot

import (
	"net/http"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authv1 "github.com/altalune-id/othra/gen/go/auth/v1"
	authv1connect "github.com/altalune-id/othra/gen/go/auth/v1/authv1connect"
	"github.com/altalune-id/othra/internal/apikey"
	"github.com/altalune-id/othra/internal/auth"
	"github.com/altalune-id/othra/internal/kernel/events"
	"github.com/altalune-id/othra/internal/kernel/limits"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/org/member"
)

type invitee struct {
	id     uuid.UUID
	cookie string
}

func (f *apiFixture) orglessPerson(t *testing.T, email string) invitee {
	t.Helper()
	id := f.person(t, email)
	s := f.sessionOf(t, session.Principal{Source: session.SourceOIDC, UserID: id, Email: email, VerifiedEmail: email})
	return invitee{id: id, cookie: s.cookie}
}

func (f *apiFixture) provenCookie(t *testing.T, p session.Principal) string {
	t.Helper()
	p.VerifiedEmail = p.Email
	return f.sessionOf(t, p).cookie
}

func (f *apiFixture) inviteTo(t *testing.T, o *org.Org, email string) string {
	t.Helper()
	c, err := f.svcs.Invites.Create(t.Context(), member.Requester{Operator: true}, o.ID, email, member.RoleMember)
	require.NoError(t, err)
	return c.Invite.PublicID
}

func (f *apiFixture) listMyInvites(t *testing.T, cookie string) ([]*authv1.MyInvite, error) {
	t.Helper()
	resp, err := authv1connect.NewAuthServiceClient(http.DefaultClient, f.url).
		ListMyInvites(t.Context(), withCookie(connect.NewRequest(&authv1.ListMyInvitesRequest{}), cookie))
	if err != nil {
		return nil, err
	}
	return resp.Msg.GetInvites(), nil
}

func (f *apiFixture) acceptMyInvite(t *testing.T, cookie, inviteID string) (*authv1.AcceptMyInviteResponse, error) {
	t.Helper()
	resp, err := authv1connect.NewAuthServiceClient(http.DefaultClient, f.url).
		AcceptMyInvite(t.Context(), withCookie(connect.NewRequest(&authv1.AcceptMyInviteRequest{InviteId: inviteID}), cookie))
	if err != nil {
		return nil, err
	}
	return resp.Msg, nil
}

func (f *apiFixture) acceptedAt(t *testing.T, publicID string) (accepted bool) {
	t.Helper()
	require.NoError(t, f.db.QueryRowContext(t.Context(), `SELECT accepted_at IS NOT NULL FROM invites WHERE public_id = $1`, publicID).Scan(&accepted))
	return accepted
}

func (f *apiFixture) membershipCount(t *testing.T, userID uuid.UUID) (n int) {
	t.Helper()
	require.NoError(t, f.db.QueryRowContext(t.Context(), `SELECT count(*) FROM memberships WHERE user_id = $1`, userID).Scan(&n))
	return n
}

func TestMyInvites_ListsOnlyTheCallersLiveInvites(t *testing.T) {
	f := newCloudAPIFixture(t)
	ctx := t.Context()
	live, draft, revoked, expired, bobs := f.newOrg(t, "live-org"), f.newOrg(t, "draft-org"), f.newOrg(t, "revoked-org"),
		f.newOrg(t, "expired-org"), f.newOrg(t, "bobs-org")
	ana := f.orglessPerson(t, "ana@example.com")
	liveID := f.inviteTo(t, live, "ana@example.com")
	draftID := f.inviteTo(t, draft, "ana@example.com")
	revokedID := f.inviteTo(t, revoked, "ana@example.com")
	expiredID := f.inviteTo(t, expired, "ana@example.com")
	f.inviteTo(t, bobs, "bob@example.com")
	_, err := f.db.ExecContext(ctx, `UPDATE invites SET draft = true WHERE public_id = $1`, draftID)
	require.NoError(t, err)
	_, err = f.db.ExecContext(ctx, `UPDATE invites SET revoked_at = now() WHERE public_id = $1`, revokedID)
	require.NoError(t, err)
	_, err = f.db.ExecContext(ctx, `UPDATE invites SET expires_at = now() - interval '1 hour' WHERE public_id = $1`, expiredID)
	require.NoError(t, err)

	got, err := f.listMyInvites(t, ana.cookie)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, liveID, got[0].GetId())
	assert.Equal(t, live.PublicID, got[0].GetOrgId())
	assert.Equal(t, live.Name, got[0].GetOrgName())
	assert.Equal(t, "member", got[0].GetRole())

	me, err := authv1connect.NewAuthServiceClient(http.DefaultClient, f.url).
		Whoami(ctx, withCookie(connect.NewRequest(&authv1.WhoamiRequest{}), ana.cookie))
	require.NoError(t, err)
	assert.EqualValues(t, 1, me.Msg.GetPendingInviteCount())
}

func TestMyInvites_AcceptJoinsTheOrg(t *testing.T) {
	f := newCloudAPIFixture(t)
	ctx := t.Context()
	x := f.newOrg(t, "x-org")
	_, _, err := f.svcs.Webhooks.Create(tenant.Into(ctx, tenant.Context{OrgID: x.ID, ProjectID: f.firstProject(t, x)}),
		"https://example.com/hook", "", []events.Type{events.MemberAdded})
	require.NoError(t, err)
	ana := f.orglessPerson(t, "ana@example.com")
	id := f.inviteTo(t, x, "ana@example.com")

	got, err := f.acceptMyInvite(t, ana.cookie, id)
	require.NoError(t, err)
	assert.Equal(t, x.PublicID, got.GetOrg().GetId())
	assert.True(t, f.acceptedAt(t, id))

	ms, err := f.svcs.Members.ListByUser(ctx, ana.id)
	require.NoError(t, err)
	require.Len(t, ms, 1)
	assert.Equal(t, x.ID, ms[0].OrgID)
	assert.Equal(t, member.RoleMember, ms[0].Role)

	assert.Equal(t, 1, f.auditCount(t, x.ID, "member.added"))

	var added int
	require.NoError(t, f.db.QueryRowContext(ctx,
		`SELECT count(*) FROM outbox_entries WHERE org_id = $1 AND convert_from(payload, 'UTF8') LIKE '%"type":"member.added"%'`, x.ID).Scan(&added))
	assert.Positive(t, added, "member.added reaches the outbox")

	left, err := f.listMyInvites(t, ana.cookie)
	require.NoError(t, err)
	assert.Empty(t, left)
}

// SECURITY: another person's invite is neither listed nor acceptable.
func TestMyInvites_AnotherPersonCannotListOrAccept(t *testing.T) {
	f := newCloudAPIFixture(t)
	x := f.newOrg(t, "x-org")
	f.orglessPerson(t, "ana@example.com")
	bob := f.orglessPerson(t, "bob@example.com")
	id := f.inviteTo(t, x, "ana@example.com")

	got, err := f.listMyInvites(t, bob.cookie)
	require.NoError(t, err)
	for _, inv := range got {
		assert.NotEqual(t, id, inv.GetId())
	}

	_, err = f.acceptMyInvite(t, bob.cookie, id)
	require.Error(t, err)
	assert.Equal(t, "INV002", connectCode(t, err))
	assert.False(t, f.acceptedAt(t, id), "Ana's invite stays pending")
	assert.Zero(t, f.membershipCount(t, bob.id))
}

func TestMyInvites_AcceptAtOrgsJoinedIsRefused(t *testing.T) {
	f := newCloudAPIFixture(t)
	x, other := f.newOrg(t, "x-org"), f.newOrg(t, "other-org")
	ana := f.orglessPerson(t, "ana@example.com")
	_, err := f.svcs.Members.Add(t.Context(), other.ID, ana.id, member.RoleMember)
	require.NoError(t, err)
	f.override(t, limits.SubjectUser, ana.id, limits.UserOrgsJoined, 1)
	id := f.inviteTo(t, x, "ana@example.com")

	_, err = f.acceptMyInvite(t, ana.cookie, id)
	require.Error(t, err)
	assert.Equal(t, "LIM001", connectCode(t, err))
	assert.False(t, f.acceptedAt(t, id), "a refusal leaves the invite unused")
	assert.Equal(t, 1, f.membershipCount(t, ana.id))
}

func TestMyInvites_KeysAreRefused(t *testing.T) {
	f := newCloudAPIFixture(t)
	x := f.newOrg(t, "x-org")
	id := f.inviteTo(t, x, "ana@example.com")
	key := f.mint(t, apikey.KindOrg, mintableScopes()...)
	c := authv1connect.NewAuthServiceClient(http.DefaultClient, f.url)

	_, err := c.ListMyInvites(t.Context(), withBearer(connect.NewRequest(&authv1.ListMyInvitesRequest{}), key))
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	_, err = c.AcceptMyInvite(t.Context(), withBearer(connect.NewRequest(&authv1.AcceptMyInviteRequest{InviteId: id}), key))
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	assert.False(t, f.acceptedAt(t, id))
}

func TestMyInvites_AcceptInAFullOrgIsRefused(t *testing.T) {
	f := newCloudAPIFixture(t)
	x := f.newOrg(t, "x-org")
	ana := f.orglessPerson(t, "ana@example.com")
	id := f.inviteTo(t, x, "ana@example.com")
	f.override(t, limits.SubjectOrg, x.ID, limits.OrgMembers, 0)

	_, err := f.acceptMyInvite(t, ana.cookie, id)
	require.Error(t, err)
	assert.Equal(t, "LIM001", connectCode(t, err))
	assert.False(t, f.acceptedAt(t, id), "a refusal leaves the invite unused")
	assert.Zero(t, f.membershipCount(t, ana.id))
	assert.Zero(t, f.auditCount(t, x.ID, "member.added"))
}

// SECURITY: a password account never proved its email, so an invite to that address is not its own.
func TestMyInvites_APasswordAccountMatchesNothing(t *testing.T) {
	f := newCloudAPIFixture(t)
	x := f.newOrg(t, "x-org")
	id := f.person(t, "ana@example.com")
	cookie, _ := f.signInCookie(t, "ana@example.com")
	inv := f.inviteTo(t, x, "ana@example.com")

	got, err := f.listMyInvites(t, cookie)
	require.NoError(t, err)
	assert.Empty(t, got)
	_, err = f.acceptMyInvite(t, cookie, inv)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	assert.False(t, f.acceptedAt(t, inv))
	assert.Zero(t, f.membershipCount(t, id))
}

// SECURITY: a linked account whose upstream email moved on does not own invites to its old address; the unchanged one does.
func TestMyInvites_OnlyTheEmailOfThisSignInMatches(t *testing.T) {
	f := newCloudAPIFixture(t)
	x := f.newOrg(t, "x-org")
	signIn := func(email string) (session.Principal, string) {
		p, err := f.svcs.Auth.LoginOIDC(t.Context(), auth.OIDCSignIn{Subject: "sub-1", Email: email, EmailVerified: true, Name: "Ana"})
		require.NoError(t, err)
		return p, f.sessionOf(t, p).cookie
	}
	ana, _ := signIn("a@corp.example.com")
	inv := f.inviteTo(t, x, "a@corp.example.com")
	moved, movedCookie := signIn("a@new.example.com")
	require.Equal(t, ana.UserID, moved.UserID, "the subject still finds the account")
	require.Equal(t, "a@corp.example.com", moved.Email, "the stored email stays")
	old := ana
	old.VerifiedEmail = ""

	for name, cookie := range map[string]string{"moved email": movedCookie, "session with none recorded": f.sessionOf(t, old).cookie} {
		got, err := f.listMyInvites(t, cookie)
		require.NoError(t, err, name)
		assert.Empty(t, got, name)
		_, err = f.acceptMyInvite(t, cookie, inv)
		assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err), name)
	}
	assert.False(t, f.acceptedAt(t, inv))
	assert.Zero(t, f.membershipCount(t, ana.UserID))

	_, cookie := signIn("A@Corp.example.com")
	got, err := f.listMyInvites(t, cookie)
	require.NoError(t, err)
	require.Len(t, got, 1)
	_, err = f.acceptMyInvite(t, cookie, inv)
	require.NoError(t, err)
	assert.True(t, f.acceptedAt(t, inv))
}

// SECURITY: staff on a support visit act for the org they visit, never for themselves.
func TestMyInvites_ASupportVisitIsRefused(t *testing.T) {
	f := newCloudAPIFixture(t)
	x, visited := f.newOrg(t, "x-org"), f.newOrg(t, "visited-org")
	staff := f.orglessPerson(t, "staff@example.com")
	_, err := f.svcs.Members.Add(t.Context(), f.sysID, staff.id, member.RoleAdmin)
	require.NoError(t, err)
	s := f.sessionOf(t, session.Principal{Source: session.SourceOIDC, UserID: staff.id, Email: "staff@example.com", VerifiedEmail: "staff@example.com"})
	id := f.inviteTo(t, x, "staff@example.com")
	f.enterSupport(t, s, visited.PublicID)

	_, err = f.listMyInvites(t, s.cookie)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	_, err = f.acceptMyInvite(t, s.cookie, id)
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
	assert.False(t, f.acceptedAt(t, id))
}

func TestMyInvites_CreationHidesAtTheLimit(t *testing.T) {
	f := newCloudAPIFixture(t)
	ana := f.orglessPerson(t, "ana@example.com")
	me, err := f.whoami(t, "Cookie", ana.cookie)
	require.NoError(t, err)
	assert.True(t, me.GetOrgCreation())

	f.override(t, limits.SubjectUser, ana.id, limits.UserOrgsCreated, 0)
	me, err = f.whoami(t, "Cookie", ana.cookie)
	require.NoError(t, err)
	assert.False(t, me.GetOrgCreation())
}

func (f *apiFixture) firstProject(t *testing.T, o *org.Org) uuid.UUID {
	t.Helper()
	ps, err := f.svcs.Projects.List(t.Context(), o.ID)
	require.NoError(t, err)
	require.NotEmpty(t, ps)
	return ps[0].ID
}
