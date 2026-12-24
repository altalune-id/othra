package authz_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/internal/kernel/authz"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	"github.com/altalune-id/othra/scope"
)

func TestAdmits(t *testing.T) {
	person := session.Principal{Source: session.SourceLocal, UserID: uuid.New(), Scopes: []string{"webhook:*", scope.OrgRead}}
	assert.True(t, authz.Admits(person, scope.WebhookWrite))
	assert.False(t, authz.Admits(person, scope.MemberWrite))
	assert.True(t, authz.Admits(person, authz.AnyAuthenticated))

	op := session.Principal{Source: session.SourceBasic, Operator: true}
	assert.True(t, authz.Admits(op, scope.MemberWrite))

	assert.False(t, authz.Admits(session.Principal{}, authz.AnyAuthenticated), "nobody is not authenticated")
	assert.False(t, authz.Admits(person, ""), "an unmapped procedure is denied")
}

func TestAdmits_KeyHoldsOnlyAnyScopes(t *testing.T) {
	key := session.Principal{Source: session.SourceAPIKey, Scopes: []string{"*"}}
	assert.True(t, authz.Admits(key, scope.MemberRead))
	assert.False(t, authz.Admits(key, scope.MemberWrite))
	assert.False(t, authz.Admits(key, scope.ApikeyWrite))

	opKey := session.Principal{Source: session.SourceAPIKey, Operator: true}
	assert.False(t, authz.Admits(opKey, scope.MemberWrite))
	assert.True(t, authz.Admits(opKey, authz.AnyAuthenticated))
}

// SECURITY: the stdio principal holds what an org-wide key may, never a person or console scope.
func TestAdmits_SystemHoldsOnlyKeyScopes(t *testing.T) {
	sys := session.System(uuid.New())
	assert.True(t, authz.Admits(sys, scope.WebhookWrite))
	assert.True(t, authz.Admits(sys, scope.MemberRead))
	assert.False(t, authz.Admits(sys, scope.MemberWrite))
	assert.False(t, authz.Admits(sys, scope.ApikeyWrite))
	assert.True(t, authz.Admits(session.Principal{Source: session.Source("system"), Scopes: []string{"*"}}, scope.WebhookRead))
	assert.False(t, authz.Admits(session.Principal{Source: session.Source("system"), Operator: true}, scope.MemberWrite),
		"a system principal flagged operator still holds no console scope")
}

func TestAdmits_TokenNeverHoldsConsoleScopes(t *testing.T) {
	token := session.Principal{Source: session.SourceToken, UserID: uuid.New(), Scopes: []string{"*"}}
	assert.True(t, authz.Admits(token, scope.WebhookWrite))
	assert.True(t, authz.Admits(token, scope.MemberWrite))
	assert.False(t, authz.Admits(token, scope.ApikeyWrite))

	opToken := session.Principal{Source: session.SourceToken, UserID: uuid.New(), Operator: true}
	assert.False(t, authz.Admits(opToken, scope.ApikeyWrite), "the holder is checked before the operator")
}

func TestAdmits_TheWebHoldsEveryScope(t *testing.T) {
	for name, p := range map[string]session.Principal{
		"local": {Source: session.SourceLocal, UserID: uuid.New(), Scopes: []string{"*"}},
		"oidc":  {Source: session.SourceOIDC, UserID: uuid.New(), Scopes: []string{"*"}},
		"basic": {Source: session.SourceBasic, Operator: true},
	} {
		for _, perm := range []string{scope.WebhookRead, scope.MemberWrite, scope.ApikeyWrite} {
			assert.True(t, authz.Admits(p, perm), "%s %s", name, perm)
		}
	}
}

func TestRequire(t *testing.T) {
	ctx := session.PrincipalInto(context.Background(), session.Principal{Source: session.SourceLocal, UserID: uuid.New(), Scopes: []string{scope.WebhookRead}})
	assert.NoError(t, authz.Require(ctx, scope.WebhookRead))
	assert.True(t, authz.IsForbiddenError(authz.Require(ctx, scope.WebhookWrite)))
	assert.True(t, authz.IsForbiddenError(authz.Require(context.Background(), scope.WebhookRead)))
}

func TestForbiddenError(t *testing.T) {
	err := &authz.ForbiddenError{Permission: scope.WebhookWrite}
	assert.Contains(t, err.Error(), scope.WebhookWrite)
	ae := err.ToAppError()
	assert.Equal(t, apperror.CodeForbidden, ae.Code())
	assert.Equal(t, "You do not have permission to do this", ae.Message())
	assert.False(t, authz.IsForbiddenError(assert.AnError))
}

func TestAdmits_PersonOnlyNeedsAPerson(t *testing.T) {
	assert.True(t, authz.Admits(session.Principal{Source: session.SourceLocal, UserID: uuid.New()}, authz.PersonOnly))
	assert.True(t, authz.Admits(session.Principal{Source: session.SourceOIDC, UserID: uuid.New()}, authz.PersonOnly))
	for name, p := range map[string]session.Principal{
		"key":            {Source: session.SourceAPIKey, UserID: uuid.New(), Operator: true, Scopes: []string{"*"}},
		"basic operator": {Source: session.SourceBasic, Operator: true},
		"system":         session.System(uuid.New()),
		"nobody":         {},
		"local, no user": {Source: session.SourceLocal},
	} {
		assert.False(t, authz.Admits(p, authz.PersonOnly), name)
	}
}

func adminGrant() []string {
	return []string{scope.OrgRead, scope.ProjectRead, scope.WebhookRead, scope.WebhookWrite, scope.EndUserRead, scope.MemberRead, scope.MemberWrite}
}

func withoutScope(grant []string, drop string) []string {
	out := make([]string, 0, len(grant))
	for _, g := range grant {
		if g != drop {
			out = append(out, g)
		}
	}
	return out
}

func tokenIn(orgs map[uuid.UUID][]string, active uuid.UUID) session.Principal {
	return session.Principal{Source: session.SourceToken, UserID: uuid.New(), ActiveOrgID: active, Scopes: orgs[active], Orgs: orgs}
}

func TestAdmits_TokenAnyOrgGrants(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	p := tokenIn(map[uuid.UUID][]string{orgA: {scope.WebhookRead}, orgB: {scope.MemberWrite}}, orgA)
	assert.True(t, authz.Admits(p, scope.WebhookRead))
	assert.True(t, authz.Admits(p, scope.MemberWrite), "org B grants it")
	assert.False(t, authz.Admits(p, scope.EndUserRead), "no org grants it")
	assert.False(t, authz.Admits(p, scope.ApikeyWrite), "never a console scope")
}

func TestAdmits_MarkersNeedNoGrant(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	p := tokenIn(map[uuid.UUID][]string{}, orgA)
	assert.True(t, authz.Admits(p, authz.AnyAuthenticated))
	assert.True(t, authz.Admits(p, authz.PersonOnly))

	two := tokenIn(map[uuid.UUID][]string{orgA: {scope.WebhookRead}, orgB: {scope.WebhookRead}}, orgA)
	ctx := session.PrincipalInto(context.Background(), two)
	assert.Equal(t, ctx, authz.WithRequired(ctx, []string{authz.AnyAuthenticated, authz.PersonOnly}), "markers put nothing on ctx")
	assert.True(t, authz.ReachOrg(ctx, orgA))
	assert.False(t, authz.ReachOrg(ctx, orgB), "with nothing on ctx only the active org")
}

func TestAllowed_TokenReadsTenantOrgGrant(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	p := tokenIn(map[uuid.UUID][]string{orgA: adminGrant(), orgB: withoutScope(adminGrant(), scope.EndUserRead)}, orgA)
	ctx := session.PrincipalInto(context.Background(), p)
	assert.False(t, authz.Allowed(tenant.WithOrg(ctx, orgB), scope.EndUserRead))
	assert.True(t, authz.Allowed(tenant.WithOrg(ctx, orgB), scope.WebhookRead))
	assert.True(t, authz.Allowed(tenant.WithOrg(ctx, orgA), scope.EndUserRead))
	assert.False(t, authz.Allowed(ctx, scope.EndUserRead), "no tenant org")
	assert.False(t, authz.Allowed(tenant.WithOrg(ctx, uuid.New()), scope.WebhookRead), "an org the token is not in")
}

func TestAllowed_NonTokenReadsItsScopes(t *testing.T) {
	person := session.Principal{Source: session.SourceLocal, UserID: uuid.New(), ActiveOrgID: uuid.New(), Scopes: []string{scope.WebhookRead}}
	ctx := session.PrincipalInto(context.Background(), person)
	assert.True(t, authz.Allowed(ctx, scope.WebhookRead))
	assert.False(t, authz.Allowed(ctx, scope.WebhookWrite))
	assert.False(t, authz.Allowed(context.Background(), scope.WebhookRead), "no Principal")
}

func TestRequire_TokenUsesTenantOrgGrant(t *testing.T) {
	orgA, orgB := uuid.New(), uuid.New()
	p := tokenIn(map[uuid.UUID][]string{orgA: adminGrant(), orgB: withoutScope(adminGrant(), scope.EndUserRead)}, orgA)
	ctx := session.PrincipalInto(context.Background(), p)
	assert.NoError(t, authz.Require(tenant.WithOrg(ctx, orgA), scope.EndUserRead))
	assert.True(t, authz.IsForbiddenError(authz.Require(tenant.WithOrg(ctx, orgB), scope.EndUserRead)))
}
