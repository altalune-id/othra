package fakes

import (
	"context"
	"fmt"
	"strconv"
	"sync"

	"github.com/google/uuid"

	"github.com/altalune-id/othra/internal/client"
	"github.com/altalune-id/othra/nanoid"
)

// PublicIDs is a public id lookup test double: Org, Project, User and Resource register an id with a slug and return its new public id.
type PublicIDs struct {
	mu    sync.Mutex
	refs  map[string]map[string]publicRef
	pubs  map[string]map[uuid.UUID]string
	slugs map[uuid.UUID]string
	// Err fails every lookup.
	Err error
}

type publicRef struct{ id, orgID uuid.UUID }

const (
	kindOrg      = "org"
	kindProject  = "project"
	kindUser     = "user"
	kindResource = "resource"
	kindRole     = "role"
)

// NewPublicIDs returns an empty lookup.
func NewPublicIDs() *PublicIDs {
	return &PublicIDs{refs: map[string]map[string]publicRef{}, pubs: map[string]map[uuid.UUID]string{}, slugs: map[uuid.UUID]string{}}
}

// Org registers an org and returns its public id.
func (f *PublicIDs) Org(id uuid.UUID) string { return f.add(kindOrg, id, uuid.Nil) }

// Project registers a project of orgID and returns its public id.
func (f *PublicIDs) Project(id, orgID uuid.UUID) string { return f.add(kindProject, id, orgID) }

// User registers a user and returns its public id.
func (f *PublicIDs) User(id uuid.UUID) string { return f.add(kindUser, id, uuid.Nil) }

// Resource registers a webhook endpoint of orgID and returns its public id.
func (f *PublicIDs) Resource(id, orgID uuid.UUID) string { return f.add(kindResource, id, orgID) }

func (f *PublicIDs) add(kind string, id, orgID uuid.UUID) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pub, ok := f.pubs[kind][id]; ok {
		return pub
	}
	pub := nanoid.MustNew(21)
	if f.refs[kind] == nil {
		f.refs[kind], f.pubs[kind] = map[string]publicRef{}, map[uuid.UUID]string{}
	}
	f.refs[kind][pub] = publicRef{id: id, orgID: orgID}
	f.pubs[kind][id] = pub
	f.slugs[id] = kind + "-" + strconv.Itoa(len(f.slugs)+1)
	return pub
}

// SlugOf returns the slug registered with id, or "" when none was.
func (f *PublicIDs) SlugOf(id uuid.UUID) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.slugs[id]
}

func (f *PublicIDs) find(kind, publicID string) (publicRef, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return publicRef{}, false, f.Err
	}
	r, ok := f.refs[kind][publicID]
	return r, ok, nil
}

func (f *PublicIDs) publicID(kind string, id uuid.UUID) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return "", f.Err
	}
	pub, ok := f.pubs[kind][id]
	if !ok {
		return "", fmt.Errorf("fakes: no public id for %s %s", kind, id)
	}
	return pub, nil
}

// OrgID implements the org lookup ports.
func (f *PublicIDs) OrgID(_ context.Context, publicID string) (uuid.UUID, bool, error) {
	r, ok, err := f.find(kindOrg, publicID)
	return r.id, ok, err
}

// MembersURL implements invite.OrgIDs with a fixed console path.
func (f *PublicIDs) MembersURL(_ context.Context, _ uuid.UUID) (string, error) {
	return "/console/o/org/settings/members", nil
}

// IDByPublicID implements invite.OrgIDs; an unknown public id is an error.
func (f *PublicIDs) IDByPublicID(_ context.Context, publicID string) (uuid.UUID, error) {
	r, ok, err := f.find(kindOrg, publicID)
	if err == nil && !ok {
		err = fmt.Errorf("fakes: unknown org %q", publicID)
	}
	return r.id, err
}

// OrgPublicID implements the org lookup ports.
func (f *PublicIDs) OrgPublicID(_ context.Context, id uuid.UUID) (string, error) {
	return f.publicID(kindOrg, id)
}

// ProjectID implements the project lookup ports.
func (f *PublicIDs) ProjectID(_ context.Context, publicID string) (id, orgID uuid.UUID, ok bool, err error) {
	r, ok, err := f.find(kindProject, publicID)
	return r.id, r.orgID, ok, err
}

// ClientProject implements client.Refs; the console route names the org and project by their registered slugs.
func (f *PublicIDs) ClientProject(_ context.Context, publicID string) (client.ProjectRef, bool, error) {
	r, ok, err := f.find(kindProject, publicID)
	if err != nil || !ok {
		return client.ProjectRef{}, false, err
	}
	org, prj := f.SlugOf(r.orgID), f.SlugOf(r.id)
	return client.ProjectRef{
		ID: r.id, OrgID: r.orgID,
		ConsoleURL: func(clientID string) string {
			return "https://othra.test/console/o/" + org + "/projects/" + prj + "/clients/" + clientID
		},
	}, true, nil
}

// ProjectPublicID implements the project lookup ports.
func (f *PublicIDs) ProjectPublicID(_ context.Context, id uuid.UUID) (string, error) {
	return f.publicID(kindProject, id)
}

// UserID implements the user lookup ports.
func (f *PublicIDs) UserID(_ context.Context, publicID string) (uuid.UUID, bool, error) {
	r, ok, err := f.find(kindUser, publicID)
	return r.id, ok, err
}

// UserPublicID implements the user lookup ports.
func (f *PublicIDs) UserPublicID(_ context.Context, id uuid.UUID) (string, error) {
	return f.publicID(kindUser, id)
}

// ResourceID implements apikey.Refs; a resource of another org is not found.
func (f *PublicIDs) ResourceID(_ context.Context, orgID uuid.UUID, publicID string) (uuid.UUID, bool, error) {
	r, ok, err := f.find(kindResource, publicID)
	if !ok || r.orgID != orgID {
		return uuid.Nil, false, err
	}
	return r.id, true, err
}

// ResourcePublicID implements apikey.Refs; an unregistered resource is gone (ok false).
func (f *PublicIDs) ResourcePublicID(_ context.Context, _, id uuid.UUID) (publicID string, ok bool, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return "", false, f.Err
	}
	publicID, ok = f.pubs[kindResource][id]
	return publicID, ok, nil
}

// Role registers a custom role of orgID and returns its public id.
func (f *PublicIDs) Role(id, orgID uuid.UUID) string { return f.add(kindRole, id, orgID) }

// RoleID implements role.Refs and member.Refs; it answers the role's org.
func (f *PublicIDs) RoleID(_ context.Context, publicID string) (id, orgID uuid.UUID, ok bool, err error) {
	r, ok, err := f.find(kindRole, publicID)
	return r.id, r.orgID, ok, err
}
