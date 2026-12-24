package project_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/internal/kernel/limits"
	"github.com/altalune-id/othra/internal/project"
	"github.com/altalune-id/othra/internal/testutil/fakes"
)

func TestCreate_RefusesAtOrgProjects(t *testing.T) {
	for _, slug := range []string{"web", ""} {
		store := &fakes.ProjectStore{Existing: 4}
		lim := &fakes.Limits{Max: map[limits.Key]int64{limits.OrgProjects: 4}}
		svc := project.NewService(store, fakes.Transactor{}, fakes.NoMemberships{}, nil, "", testUnexpected()).WithOrgSlugs(fakes.OrgSlugs("")).WithLimits(lim)
		org := uuid.New()

		_, err := svc.Create(t.Context(), project.CreateRequest{OrgID: org, Slug: slug, Name: "Web"})
		re, ok := errors.AsType[*limits.ReachedError](err)
		require.True(t, ok, "slug %q: %v", slug, err)
		assert.Equal(t, limits.OrgProjects, re.Key)
		assert.Nil(t, store.Saved)
		assert.Equal(t, []limits.Subject{{Kind: limits.SubjectOrg, ID: org}}, lim.Locked)

		store.Existing = 3
		_, err = svc.Create(t.Context(), project.CreateRequest{OrgID: org, Slug: slug, Name: "Web"})
		require.NoError(t, err)
		assert.True(t, store.SavedInTx)
	}
}

func TestCreate_DefaultProjectCounts(t *testing.T) {
	lim := &fakes.Limits{Max: map[limits.Key]int64{limits.OrgProjects: 0}}
	svc := project.NewService(&fakes.ProjectStore{}, fakes.Transactor{}, fakes.NoMemberships{}, nil, "", testUnexpected()).WithOrgSlugs(fakes.OrgSlugs("")).WithLimits(lim)
	_, err := svc.Create(t.Context(), project.CreateRequest{OrgID: uuid.New(), Slug: project.DefaultSlug, Name: project.DefaultName})
	assert.True(t, limits.IsReachedError(err), "%v", err)
}

func TestCreateSystem_IsNeverLimited(t *testing.T) {
	lim := &fakes.Limits{Max: map[limits.Key]int64{limits.OrgProjects: 0}}
	svc := project.NewService(&fakes.ProjectStore{}, fakes.Transactor{}, fakes.NoMemberships{}, nil, "", testUnexpected()).WithLimits(lim)
	_, err := svc.CreateSystem(t.Context(), uuid.New())
	require.NoError(t, err)
	assert.Empty(t, lim.Locked)
}
