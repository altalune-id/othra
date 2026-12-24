//go:build integration

package project_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/internal/kernel/db"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/project"
	"github.com/altalune-id/othra/internal/testutil/fakes"
)

func TestCreate_JoinsOuterUnitOfWork(t *testing.T) {
	for _, tc := range []struct {
		name    string
		hookErr error
		want    int
	}{
		{name: "hook fails", hookErr: errors.New("after create failed"), want: 0},
		{name: "hook succeeds", want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newProjectFixture(t)
			unexpected := apperror.NewReporter(nil, false).Unexpected
			uow := db.NewTransactor(f.pool)
			projects := project.NewService(f.projects, uow, fakes.NoMemberships{}, nil, "", unexpected).WithOrgSlugs(fakes.OrgSlugs("acme"))
			var orgID uuid.UUID
			orgs := org.NewService(f.orgs, uow, fakes.NoMemberRoles{},
				func(ctx context.Context, o *org.Org) error {
					orgID = o.ID
					if _, err := projects.Create(ctx, project.CreateRequest{OrgID: o.ID, Slug: project.DefaultSlug, Name: "Default"}); err != nil {
						return err
					}
					return tc.hookErr
				}, unexpected)

			_, err := orgs.Create(t.Context(), org.CreateRequest{Slug: "acme", Name: "Acme"})
			if tc.hookErr != nil {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			require.NotEqual(t, uuid.Nil, orgID)
			got, err := f.projects.List(tenant.Into(t.Context(), tenant.Context{OrgID: orgID}), orgID)
			require.NoError(t, err)
			assert.Len(t, got, tc.want)
		})
	}
}
