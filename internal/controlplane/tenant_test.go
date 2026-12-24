package controlplane

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	apikeyv1connect "github.com/altalune-id/othra/gen/go/apikey/v1/apikeyv1connect"
	authv1connect "github.com/altalune-id/othra/gen/go/auth/v1/authv1connect"
	memberv1connect "github.com/altalune-id/othra/gen/go/member/v1/memberv1connect"
	resourceserverv1connect "github.com/altalune-id/othra/gen/go/resourceserver/v1/resourceserverv1connect"
	"github.com/altalune-id/othra/internal/kernel/authn"
	"github.com/altalune-id/othra/internal/kernel/authz"
	"github.com/altalune-id/othra/internal/kernel/db"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	"github.com/altalune-id/othra/internal/permission"
)

type procRequest struct {
	connect.AnyRequest
	proc string
}

func (r procRequest) Spec() connect.Spec { return connect.Spec{Procedure: r.proc} }

type tenantSeen struct {
	called   bool
	readOnly bool
	org      uuid.UUID
}

func callTenant(t *testing.T, table authn.PermissionTable, p session.Principal, proc string) (tenantSeen, error) {
	t.Helper()
	var seen tenantSeen
	next := func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		seen = tenantSeen{called: true, readOnly: db.ReadOnly(ctx), org: tenant.Peek(ctx).OrgID}
		return connect.NewResponse(&emptypb.Empty{}), nil
	}
	_, err := tenantFromPrincipal(table)(next)(session.PrincipalInto(context.Background(), p), procRequest{connect.NewRequest(&emptypb.Empty{}), proc})
	return seen, err
}

func TestTenant_SupportRules(t *testing.T) {
	table := authn.PermissionTable(permission.Table())
	table["/test.v1.StaffService/Act"] = []string{authz.StaffOnly}
	sup := session.Principal{Source: session.SourceOIDC, UserID: uuid.New(), Staff: true, ActiveOrgID: uuid.New(),
		Support: &session.Support{OrgID: uuid.New(), Mode: session.SupportRead, ExpiresAt: time.Now().Add(time.Hour)}}

	staffProcs := 0
	for proc, perms := range table {
		if len(perms) == 1 && perms[0] == authz.StaffOnly {
			staffProcs++
			seen, err := callTenant(t, table, sup, proc)
			require.NoError(t, err, proc)
			assert.False(t, seen.readOnly, "%s: staff act on the platform, unmarked", proc)
		}
	}
	assert.Positive(t, staffProcs)

	for _, proc := range []string{
		apikeyv1connect.APIKeyServiceCreateAPIKeyProcedure,
		apikeyv1connect.APIKeyServiceRevokeAPIKeyProcedure,
		authv1connect.AuthServiceSetActiveOrgProcedure,
		memberv1connect.MemberServiceLeaveOrgProcedure,
		authv1connect.AuthServiceChangePasswordProcedure,
		resourceserverv1connect.ResourceServerServiceVerifyResourceServerProcedure,
	} {
		seen, err := callTenant(t, table, sup, proc)
		_, ok := errors.AsType[*authz.SupportReadOnlyError](err)
		assert.True(t, ok, "%s: got %v", proc, err)
		assert.False(t, seen.called, proc)
	}

	seen, err := callTenant(t, table, sup, authv1connect.AuthServiceWhoamiProcedure)
	require.NoError(t, err)
	assert.True(t, seen.called, "whoami runs in support")

	reads := 0
	for proc, perms := range table {
		if _, out := supportCallsOut[proc]; out {
			continue
		}
		if len(perms) == 1 && strings.HasSuffix(perms[0], ":read") {
			reads++
			seen, err := callTenant(t, table, sup, proc)
			require.NoError(t, err, proc)
			assert.True(t, seen.readOnly, "%s runs read-only", proc)
			assert.Equal(t, sup.ActiveOrgID, seen.org, proc)
		}
	}
	assert.Positive(t, reads)

	person := session.Principal{Source: session.SourceOIDC, UserID: uuid.New(), Staff: true, ActiveOrgID: uuid.New()}
	for proc := range table {
		seen, err := callTenant(t, table, person, proc)
		require.NoError(t, err, proc)
		assert.False(t, seen.readOnly, "%s: no support, never marked", proc)
	}
}

func TestSupportCallsOut_NamesReadsThatSpendOrCallOut(t *testing.T) {
	assert.ElementsMatch(t, []string{
		resourceserverv1connect.ResourceServerServiceVerifyResourceServerProcedure,
	}, slices.Collect(maps.Keys(supportCallsOut)))
	for proc, reason := range supportCallsOut {
		assert.Contains(t, permission.Table(), proc)
		assert.NotEmpty(t, reason, proc)
	}
}
