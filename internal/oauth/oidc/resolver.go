package oidc

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/internal/kernel/ratelimit"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	"github.com/altalune-id/othra/internal/project"
	"github.com/altalune-id/othra/internal/web/layout"
)

const cacheTTL = 30 * time.Second

// LookupIPRule limits issuer lookups that miss the cache per client IP: 120 a minute, 60 at once.
func LookupIPRule() ratelimit.Rule {
	return ratelimit.Rule{Name: "issuer-lookup-ip", Rate: 120, Per: time.Minute, Burst: 60}
}

// Resolver turns a request's {handle} into its issuer through a 30 s cache shared by the issuer documents and the hosted pages.
type Resolver struct {
	issuers    Issuers
	keys       Publisher
	publicBase string
	unexpected apperror.UnexpectedFunc
	limiter    ratelimit.Limiter
	ipHeader   string
	hops       int
	cache      *issuerCache
	now        func() time.Time
	cimd       CIMDAdmissions
	introspect bool
}

// NewResolver builds the Resolver; publicBase starts every issuer URL and cimd says which projects admit CIMD clients.
func NewResolver(issuers Issuers, keys Publisher, cimd CIMDAdmissions, publicBase string, unexpected apperror.UnexpectedFunc) *Resolver {
	return &Resolver{
		issuers: issuers, keys: keys, cimd: cimd, publicBase: publicBase, unexpected: unexpected, limiter: ratelimit.Disabled(),
		cache: &issuerCache{ttl: cacheTTL, entries: map[string]*issuerEntry{}}, now: time.Now,
	}
}

// WithLimiter limits cache-missing lookups per client IP, read from ipHeader or through trustedHops proxies.
func (s *Resolver) WithLimiter(l ratelimit.Limiter, ipHeader string, trustedHops int) *Resolver {
	s.limiter, s.ipHeader, s.hops = l, ipHeader, trustedHops
	return s
}

// WithIntrospection advertises the introspection endpoint in every issuer's metadata.
func (s *Resolver) WithIntrospection() *Resolver {
	s.introspect = true
	return s
}

// SetClock replaces the cache's clock, for tests.
func (s *Resolver) SetClock(now func() time.Time) { s.now = now }

// Forget drops a project's cached issuer, after its keys or handle change.
func (s *Resolver) Forget(projectID uuid.UUID) { s.cache.forget(projectID) }

// Resolve returns the issuer of r's {handle}: ErrUnknownIssuer, a *LookupLimitedError, or another error the caller answers as unavailable.
func (s *Resolver) Resolve(r *http.Request) (*project.Issuer, error) {
	e, err := s.entry(r)
	if err != nil {
		return nil, err
	}
	return e.issuer, nil
}

// SECURITY: an unknown, reserved (but system) or malformed handle is one ErrUnknownIssuer; only a well-formed miss reaches the database.
func (s *Resolver) entry(r *http.Request) (*issuerEntry, error) {
	handle := r.PathValue("handle")
	if handle != project.SystemHandle && project.ValidateIssuerHandle(handle) != nil {
		return nil, ErrUnknownIssuer
	}
	now := s.now()
	if e := s.cache.get(handle, now); e != nil {
		return e, nil
	}
	if retry, limited := s.limited(r); limited {
		return nil, &LookupLimitedError{RetryAfter: retry}
	}
	e, err := s.load(r.Context(), handle)
	if err != nil {
		return nil, err
	}
	s.cache.put(handle, e, now)
	return e, nil
}

func (s *Resolver) load(ctx context.Context, handle string) (*issuerEntry, error) {
	i, err := s.issuers.ResolveIssuer(ctx, handle)
	if project.IsNotFoundError(err) {
		return nil, ErrUnknownIssuer
	}
	if err != nil {
		return nil, err
	}
	scoped := tenant.Into(ctx, tenant.Context{OrgID: i.OrgID, ProjectID: i.ProjectID})
	jwks, err := s.keys.JWKS(scoped, i.ProjectID)
	if err != nil {
		return nil, err
	}
	cimd, err := s.cimd.AcceptsCIMD(scoped, i.OrgID, i.ProjectID)
	if err != nil {
		return nil, err
	}
	discovery, err := json.Marshal(Discovery(project.IssuerURL(s.publicBase, i.Handle), Features{CIMD: cimd, Introspection: s.introspect}))
	if err != nil {
		return nil, err
	}
	return &issuerEntry{issuer: i, discovery: newDocument(discovery), jwks: newDocument(jwks)}, nil
}

// SECURITY: a broken limiter lets lookups through, so a Redis outage never takes every issuer's keys offline.
func (s *Resolver) limited(r *http.Request) (int, bool) {
	rule := LookupIPRule()
	res, err := s.limiter.Allow(r.Context(), ratelimit.Key(rule, ratelimit.IPSubject(layout.ClientIP(r, s.ipHeader, s.hops))), rule)
	if err != nil {
		if s.unexpected != nil {
			_ = s.unexpected(r.Context(), "oidc: rate limit", err)
		}
		return 0, false
	}
	if res.Allowed {
		return 0, false
	}
	return res.RetryAfterSeconds(), true
}
