package org

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/internal/kernel/audit"
	"github.com/altalune-id/othra/internal/kernel/db"
	"github.com/altalune-id/othra/internal/kernel/limits"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	slugpkg "github.com/altalune-id/othra/slug"
)

const systemSlug = "default"

// Service is the org application service: the driving port surfaces call.
type Service struct {
	store           Store
	uow             db.Transactor
	unexpected      apperror.UnexpectedFunc
	afterCreate     func(ctx context.Context, o *Org) error
	creationAllowed bool
	memberRoles     MemberRoles
	limits          Limits
	staff           Staff
	auditor         Auditor
}

// NewService builds a Service over store; Create runs afterCreate, unless nil, in its unit of work on uow.
func NewService(
	store Store, uow db.Transactor, roles MemberRoles, afterCreate func(ctx context.Context, o *Org) error, unexpected apperror.UnexpectedFunc,
) *Service {
	return &Service{store: store, uow: uow, memberRoles: roles, afterCreate: afterCreate, unexpected: unexpected, creationAllowed: true}
}

// WithAuditor records every change to an org's name or slug.
func (s *Service) WithAuditor(a Auditor) *Service {
	s.auditor = a
	return s
}

// WithCreation sets whether Create may add orgs; boot passes the OrgCreation capability.
func (s *Service) WithCreation(allowed bool) *Service {
	s.creationAllowed = allowed
	return s
}

// CreationAllowed reports whether Create may add orgs on this deployment.
func (s *Service) CreationAllowed() bool { return s.creationAllowed }

// MemberRole returns userID's role in orgID and what it grants; ok is false for a non-member.
func (s *Service) MemberRole(ctx context.Context, orgID, userID uuid.UUID) (role string, permissions []string, ok bool, err error) {
	role, permissions, ok, err = s.memberRoles.Role(ctx, orgID, userID)
	if err != nil {
		return "", nil, false, s.errOrReport(ctx, "org: member role", err)
	}
	return role, permissions, ok, nil
}

// WithLimits makes Create check the user.orgs_created limit.
func (s *Service) WithLimits(l Limits) *Service {
	s.limits = l
	return s
}

// WithStaffLookup exempts staff from the user.orgs_created limit.
func (s *Service) WithStaffLookup(st Staff) *Service {
	s.staff = st
	return s
}

// CreateRequest is the input to Create.
type CreateRequest struct {
	ID        uuid.UUID
	Slug      string
	Name      string
	CreatedBy uuid.UUID
}

// Create persists a new org and runs the after-create hook in one unit of work; an empty slug is generated, retrying on collision.
func (s *Service) Create(ctx context.Context, req CreateRequest) (*Org, error) {
	if !s.creationAllowed {
		return nil, &CreationDisabledError{}
	}
	var hookErr error
	save := func(slug string) (*Org, error) {
		o, err := NewOrg(slug, req.Name, req.CreatedBy)
		if err != nil {
			return nil, err
		}
		// SECURITY: orgs and their first rows are scoped by the new org's own id, never the caller's active org.
		scoped := tenant.Into(ctx, tenant.Context{OrgID: o.ID, UserID: req.CreatedBy})
		return o, s.uow.RunInTx(scoped, func(ctx context.Context) error {
			if err := s.checkCreate(ctx, req.CreatedBy); err != nil {
				return err
			}
			if err := s.store.Save(ctx, o); err != nil {
				return err
			}
			if s.afterCreate == nil {
				return nil
			}
			hookErr = s.afterCreate(ctx, o)
			return hookErr
		})
	}
	var o *Org
	var err error
	if strings.TrimSpace(req.Slug) == "" {
		o, err = slugpkg.Retry(slugpkg.MaxAttempts, IsAlreadyExistsError, save)
	} else {
		o, err = save(req.Slug)
	}
	switch {
	case hookErr != nil:
		return nil, s.errOrReport(ctx, "org: after create", hookErr)
	case err != nil:
		return nil, s.errOrReport(ctx, "org: create", err)
	}
	return o, nil
}

// CanCreate reports whether userID may create another org now: creation is allowed here and their limit has room.
func (s *Service) CanCreate(ctx context.Context, userID uuid.UUID) (bool, error) {
	if !s.creationAllowed {
		return false, nil
	}
	exempt, err := s.exempt(ctx, userID)
	if err == nil && !exempt {
		err = s.checkCreated(ctx, userID)
	}
	if limits.IsReachedError(err) {
		return false, nil
	}
	if err != nil {
		return false, s.errOrReport(ctx, "org: can create", err)
	}
	return true, nil
}

func (s *Service) exempt(ctx context.Context, userID uuid.UUID) (bool, error) {
	if s.limits == nil || userID == uuid.Nil {
		return true, nil
	}
	if s.staff == nil {
		return false, nil
	}
	return s.staff.IsStaff(ctx, userID)
}

func (s *Service) checkCreate(ctx context.Context, userID uuid.UUID) error {
	if exempt, err := s.exempt(ctx, userID); err != nil || exempt {
		return err
	}
	if err := s.limits.Lock(ctx, limits.Subject{Kind: limits.SubjectUser, ID: userID}); err != nil {
		return err
	}
	return s.checkCreated(ctx, userID)
}

func (s *Service) checkCreated(ctx context.Context, userID uuid.UUID) error {
	n, err := s.store.CountCreatedBy(ctx, userID)
	if err != nil {
		return err
	}
	return s.limits.Check(ctx, limits.UserOrgsCreated, limits.Subject{Kind: limits.SubjectUser, ID: userID}, n)
}

// CreateSystem persists the system org (req.ID when set) without the creation gate or hook; an empty slug becomes "default" if free.
func (s *Service) CreateSystem(ctx context.Context, req CreateRequest) (*Org, error) {
	slug, err := s.systemSlug(ctx, req.Slug)
	if err != nil {
		return nil, err
	}
	o, err := NewSystemOrg(slug, req.Name, req.CreatedBy)
	if err != nil {
		return nil, err
	}
	if req.ID != uuid.Nil {
		o.ID = req.ID
	}
	if err := s.store.Save(tenant.WithOrg(ctx, o.ID), o); err != nil {
		return nil, s.errOrReport(ctx, "org: create system", err)
	}
	return o, nil
}

// NOTE: checks before inserting, since a unique violation would abort the caller's transaction.
func (s *Service) systemSlug(ctx context.Context, slug string) (string, error) {
	if slug = strings.TrimSpace(slug); slug != "" {
		return slug, nil
	}
	_, err := s.store.BySlug(ctx, systemSlug)
	switch {
	case IsNotFoundError(err):
		return systemSlug, nil
	case err != nil:
		return "", s.errOrReport(ctx, "org: system slug", err)
	}
	return slugpkg.Generate(), nil
}

// Get loads an org by id.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (*Org, error) {
	ctx = tenant.WithOrg(ctx, id)
	o, err := s.store.ByID(ctx, id)
	if err != nil {
		return nil, s.errOrReport(ctx, "org: get", err)
	}
	return o, nil
}

// BySlug loads an org by slug.
func (s *Service) BySlug(ctx context.Context, slug string) (*Org, error) {
	o, err := s.store.BySlug(ctx, slug)
	if err != nil {
		return nil, s.errOrReport(ctx, "org: by slug", err)
	}
	return o, nil
}

// ByPublicID loads an org by public id.
func (s *Service) ByPublicID(ctx context.Context, publicID string) (*Org, error) {
	o, err := s.store.ByPublicID(ctx, publicID)
	if err != nil {
		return nil, s.errOrReport(ctx, "org: by public id", err)
	}
	return o, nil
}

// System returns the deployment's system org.
func (s *Service) System(ctx context.Context) (*Org, error) {
	o, err := s.store.System(ctx)
	if err != nil {
		return nil, s.errOrReport(ctx, "org: system", err)
	}
	return o, nil
}

// List returns every org.
func (s *Service) List(ctx context.Context) ([]*Org, error) {
	orgs, err := s.store.List(ctx)
	if err != nil {
		return nil, s.errOrReport(ctx, "org: list", err)
	}
	return orgs, nil
}

// ListForUser returns the orgs userID is a member of, oldest first.
func (s *Service) ListForUser(ctx context.Context, userID uuid.UUID) ([]*Org, error) {
	orgs, err := s.store.ListForUser(ctx, userID)
	if err != nil {
		return nil, s.errOrReport(ctx, "org: list for user", err)
	}
	return orgs, nil
}

// ListAll returns every org, oldest first, for an operator: it enumerates the ids, then reads each org in its own scope.
func (s *Service) ListAll(ctx context.Context) ([]*Org, error) {
	ids, err := s.IDs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*Org, 0, len(ids))
	for _, id := range ids {
		o, err := s.Get(ctx, id)
		if IsNotFoundError(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
}

// IDs returns every org id, oldest first, for work that then runs each org scoped.
func (s *Service) IDs(ctx context.Context) ([]uuid.UUID, error) {
	ids, err := s.store.IDs(ctx)
	if err != nil {
		return nil, s.errOrReport(ctx, "org: ids", err)
	}
	return ids, nil
}

// Update changes an org's display name and slug.
func (s *Service) Update(ctx context.Context, id uuid.UUID, name, slug string) (*Org, error) {
	ctx = tenant.WithOrg(ctx, id)
	var out *Org
	err := s.uow.RunInTx(ctx, func(ctx context.Context) error {
		o, err := s.store.ByID(ctx, id)
		if err != nil {
			return err
		}
		if o.IsSystem {
			return &SystemManagedError{}
		}
		detail := map[string]string{}
		fromName, fromSlug := o.Name, o.Slug
		if err := o.Update(name, slug); err != nil {
			return err
		}
		if o.Name != fromName {
			detail["from_name"], detail["to_name"] = fromName, o.Name
		}
		if o.Slug != fromSlug {
			detail["from_slug"], detail["to_slug"] = fromSlug, o.Slug
		}
		if err := s.store.Save(ctx, o); err != nil {
			return err
		}
		out = o
		if s.auditor == nil || len(detail) == 0 {
			return nil
		}
		detail["name"] = o.Name
		return s.auditor.Record(ctx, audit.Event{OrgID: o.ID, Action: "org.updated", TargetKind: "org", TargetID: o.PublicID, Detail: detail})
	})
	if err != nil {
		return nil, s.errOrReport(ctx, "org: update", err)
	}
	return out, nil
}

// ListActivity returns up to limit of orgID's audit entries after the cursor, newest first, and the next page's cursor.
func (s *Service) ListActivity(ctx context.Context, orgID uuid.UUID, after audit.Cursor, limit int) ([]audit.Entry, audit.Cursor, error) {
	if s.auditor == nil {
		return nil, audit.Cursor{}, nil
	}
	ctx = tenant.WithOrg(ctx, orgID)
	out, next, err := s.auditor.List(ctx, orgID, after, limit)
	if err != nil {
		return nil, audit.Cursor{}, s.errOrReport(ctx, "org: list activity", err)
	}
	return out, next, nil
}

func (s *Service) errOrReport(ctx context.Context, message string, err error) error {
	if IsExpectedError(err) || limits.IsReachedError(err) {
		return err
	}
	return s.unexpected(ctx, message, err)
}
