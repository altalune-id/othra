package apikey

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/internal/kernel/authn"
	"github.com/altalune-id/othra/internal/kernel/secret"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	"github.com/altalune-id/othra/internal/kernel/usage"
	"github.com/altalune-id/othra/internal/org/member"
	"github.com/altalune-id/othra/scope"
)

// Authenticator verifies an API key and builds its Principal.
type Authenticator struct {
	store      Reader
	usage      *usage.Worker
	scheme     Scheme
	owners     OwnerRoles
	unexpected apperror.UnexpectedFunc
	contact    string
	now        func() time.Time
}

var _ authn.Authenticator = (*Authenticator)(nil)

// NewAuthenticator binds an Authenticator to its store, usage recorder, scheme and owner roles; recorder and unexpected may be nil.
func NewAuthenticator(
	store Reader,
	recorder *usage.Worker,
	scheme Scheme,
	owners OwnerRoles,
	unexpected apperror.UnexpectedFunc,
) *Authenticator {
	return &Authenticator{
		store:      store,
		usage:      recorder,
		scheme:     scheme,
		owners:     owners,
		unexpected: unexpected,
		now:        func() time.Time { return time.Now().UTC() },
	}
}

// WithContact names who the holder of a key is told to ask when its creator is suspended.
func (a *Authenticator) WithContact(contact string) *Authenticator {
	a.contact = contact
	return a
}

// Authenticate implements authn.Authenticator. SECURITY: every rejection is one opaque *authn.UnauthorizedError, but a suspended creator.
func (a *Authenticator) Authenticate(ctx context.Context, c authn.Credential) (session.Principal, error) {
	if c.Kind != authn.KindAPIKey || !strings.HasPrefix(c.Token, a.scheme.Prefix()) {
		return session.Principal{}, &authn.UnauthorizedError{}
	}
	now := a.now()
	k, err := a.store.BySecretHash(ctx, secret.Sum(c.Token))
	if err != nil {
		if !IsNotFoundError(err) && a.unexpected != nil {
			_ = a.unexpected(ctx, "apikey: authenticate", err)
		}
		return session.Principal{}, &authn.UnauthorizedError{}
	}
	if !k.Usable(now) {
		return session.Principal{}, &authn.UnauthorizedError{}
	}
	p, err := a.capByCreator(ctx, k, principalFor(k, now))
	if err != nil {
		return session.Principal{}, err
	}
	if a.usage != nil {
		a.usage.Record(tenant.Context{OrgID: k.OrgID}, k.ID, now)
	}
	return p, nil
}

// SECURITY: a key never exceeds its creator's current role, and stops while they are out of the org or suspended.
func (a *Authenticator) capByCreator(ctx context.Context, k *APIKey, p session.Principal) (session.Principal, error) {
	if k.CreatedBy == uuid.Nil {
		if k.Kind == KindPersonal {
			return session.Principal{}, &authn.UnauthorizedError{}
		}
		p.Scopes = within(p.Scopes, orphanPermissions())
		return p, nil
	}
	if a.owners == nil {
		return session.Principal{}, &authn.UnauthorizedError{}
	}
	granted, ok, err := a.owners.Permissions(ctx, k.OrgID, k.CreatedBy)
	if err != nil {
		if a.unexpected != nil {
			_ = a.unexpected(ctx, "apikey: creator role", err)
		}
		return session.Principal{}, &authn.UnauthorizedError{}
	}
	if !ok {
		return session.Principal{}, &authn.UnauthorizedError{}
	}
	suspended, err := a.owners.Suspended(ctx, k.CreatedBy)
	if err != nil {
		if a.unexpected != nil {
			_ = a.unexpected(ctx, "apikey: creator suspended", err)
		}
		return session.Principal{}, &authn.UnauthorizedError{}
	}
	if suspended {
		return session.Principal{}, &authn.SuspendedError{Contact: a.contact}
	}
	p.Scopes = within(p.Scopes, granted)
	if k.Kind == KindPersonal {
		p.OwnerID = k.CreatedBy
	}
	return p, nil
}

func orphanPermissions() []string {
	out := []string{}
	for _, s := range scope.Names() {
		orphanWrite := s == scope.MemberWrite || s == scope.ApikeyWrite || s == scope.RoleWrite
		if !orphanWrite && scope.Grants(member.BuiltinPermissions(member.RoleAdmin), s) {
			out = append(out, s)
		}
	}
	return out
}

func within(scopes, granted []string) []string {
	return slices.DeleteFunc(scopes, func(s string) bool { return !scope.Grants(granted, s) })
}

// SECURITY: a key is never an operator, and scopes a key can't hold left in an old row are dropped.
func principalFor(k *APIKey, now time.Time) session.Principal {
	return session.Principal{
		UserID:          uuid.Nil,
		KeyID:           k.ID,
		KeyHint:         k.SecretHint,
		Name:            k.Name,
		Source:          session.SourceAPIKey,
		Scopes:          keyHeld(k.Scopes),
		ActiveOrgID:     k.OrgID,
		ActiveProjectID: k.ProjectID,
		ProjectIDs:      k.ReachableProjects(),
		AllProjects:     k.AllProjects,
		ResourceIDs:     slices.Clone(k.ResourceIDs),
		IssuedAt:        now,
	}
}

func keyHeld(scopes []string) []string {
	out := make([]string, 0, len(scopes))
	for _, s := range scopes {
		if scope.Holds(s, scope.HolderAny) {
			out = append(out, s)
		}
	}
	return out
}
