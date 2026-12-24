package org

import (
	"context"

	"github.com/google/uuid"

	"github.com/altalune-id/othra/internal/kernel/audit"
	"github.com/altalune-id/othra/internal/kernel/limits"
)

// MemberRoles gives a person's role in an org and the permissions it grants there; ok is false when they are not a member.
type MemberRoles interface {
	Role(ctx context.Context, orgID, userID uuid.UUID) (role string, permissions []string, ok bool, err error)
}

// Limits locks the subjects a create counts against and checks a count against its limit; both join the transaction on ctx.
type Limits interface {
	Lock(ctx context.Context, subs ...limits.Subject) error
	Check(ctx context.Context, key limits.Key, sub limits.Subject, used int64) error
}

// Staff tells whether a person is staff, who are exempt from the user limits.
type Staff interface {
	IsStaff(ctx context.Context, userID uuid.UUID) (bool, error)
}

// Auditor records an org change, joining the transaction on ctx, and pages an org's activity newest first.
type Auditor interface {
	Record(ctx context.Context, e audit.Event) error
	List(ctx context.Context, orgID uuid.UUID, after audit.Cursor, limit int) ([]audit.Entry, audit.Cursor, error)
}
