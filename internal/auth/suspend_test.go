package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/internal/kernel/authn"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/org/member"
	"github.com/altalune-id/othra/internal/user"
)

func suspend(u *user.User) {
	at := time.Now().UTC()
	u.SuspendedAt = &at
}

func isSuspended(t *testing.T, err error) {
	t.Helper()
	se, ok := errors.AsType[*authn.SuspendedError](err)
	require.True(t, ok, "got %v", err)
	assert.Equal(t, "help@example.com", se.Contact)
}

func (f *fixture) withContact() {
	d := f.svc.deps
	d.Contact = "help@example.com"
	staff := f.svc.staff
	f.svc = NewService(d).WithStaff(staff)
}

func TestLoginLocal_Suspended(t *testing.T) {
	f := newFixture(t, BasicCredentials{})
	f.withContact()
	u := f.addUser(t, "ada@example.com", true)
	f.join(t, f.addOrg(t, false), u, member.RoleOwner)
	suspend(u)

	_, err := f.svc.LoginLocal(context.Background(), Credentials{Email: "ada@example.com", Password: testPassword})
	isSuspended(t, err)
	assert.Empty(t, f.signIns.calls, "no sign-in is recorded")

	_, err = f.svc.LoginLocal(context.Background(), Credentials{Email: "ada@example.com", Password: "wrong password here"})
	assert.True(t, IsInvalidCredentialsError(err), "a wrong password never learns of the suspension")
}

func TestRefresh_Suspended(t *testing.T) {
	f := newFixture(t, BasicCredentials{})
	f.withContact()
	u := f.addUser(t, "ada@example.com", true)
	f.join(t, f.addOrg(t, false), u, member.RoleOwner)
	p := principalOf(u, time.Now())
	_, err := f.svc.Refresh(context.Background(), p)
	require.NoError(t, err)

	suspend(u)
	_, err = f.svc.Refresh(context.Background(), p)
	isSuspended(t, err)
	p.Source = session.SourceOIDC
	_, err = f.svc.RefreshSession(context.Background(), "sid", p)
	isSuspended(t, err)
}

func TestOIDCCallback_Suspended(t *testing.T) {
	f := newOIDCFixture(t, false)
	f.withContact()
	ada := f.linked(t, "ada@example.com", "sub-1")
	f.join(t, f.sys, ada, member.RoleOwner)
	suspend(ada)
	_, err := f.svc.LoginOIDC(context.Background(), signIn("sub-1", "ada@example.com"))
	isSuspended(t, err)
}

func TestToken_SuspendedIsForbiddenNotUnavailable(t *testing.T) {
	f := newOIDCFixture(t, false)
	f.withContact()
	ada := f.linked(t, "ada@example.com", "sub-1")
	f.join(t, f.sys, ada, member.RoleOwner)
	suspend(ada)
	_, err := f.token(t, tokenFor("sub-1", "org:read"))
	isSuspended(t, err)
	assert.False(t, authn.IsUnavailableError(err))
	_, ok := errors.AsType[*authn.UnavailableError](err)
	assert.False(t, ok)
}

// SECURITY: a suspended person neither takes a seat nor gets their account linked by signing in with an invite.
func TestLoginOIDC_SuspendedTakesNoSeat(t *testing.T) {
	for _, linked := range []bool{true, false} {
		f := newOIDCFixture(t, false)
		f.withContact()
		shop := f.addOrg(t, false)
		publicID, _ := f.invite(t, shop, "ada@example.com", member.RoleMember)
		ada := f.addUser(t, "ada@example.com", true)
		if linked {
			ada.IDPIssuer, ada.IDPSubject = ConsoleIssuer, "sub-1"
		}
		suspend(ada)
		in := signIn("sub-1", "ada@example.com")
		in.Invite = publicID
		_, err := f.svc.LoginOIDC(t.Context(), in)
		isSuspended(t, err)
		assert.Empty(t, f.invites.accepted, "linked=%v", linked)
		assert.Equal(t, linked, ada.IDPSubject != "", "a suspended account is not linked")
	}
}

func TestService_SuspendedByEmail(t *testing.T) {
	f := newFixture(t, BasicCredentials{})
	ada := f.addUser(t, "ada@example.com", true)
	require.NoError(t, f.svc.Suspended(t.Context(), ada.Email))
	require.NoError(t, f.svc.Suspended(t.Context(), "nobody@example.com"))
	now := time.Now().UTC()
	ada.SuspendedAt = &now
	assert.True(t, authn.IsSuspendedError(f.svc.Suspended(t.Context(), ada.Email)))
}
