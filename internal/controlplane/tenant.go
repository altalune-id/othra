package controlplane

import (
	"context"
	"slices"

	"connectrpc.com/connect"

	authv1connect "github.com/altalune-id/othra/gen/go/auth/v1/authv1connect"
	resourceserverv1connect "github.com/altalune-id/othra/gen/go/resourceserver/v1/resourceserverv1connect"
	"github.com/altalune-id/othra/internal/kernel/authn"
	"github.com/altalune-id/othra/internal/kernel/authz"
	"github.com/altalune-id/othra/internal/kernel/db"
	"github.com/altalune-id/othra/internal/kernel/session"
)

// SECURITY: supportCallsOut lists reads that spend the org's credentials or call its external services, refused in support.
var supportCallsOut = map[string]string{ //nolint:gochecknoglobals // a fixed list.
	resourceserverv1connect.ResourceServerServiceVerifyResourceServerProcedure: "calls the customer's server and stores what it answers",
}

// SECURITY: in support, staff calls run unmarked, the person's own calls but Whoami are refused, and the rest only read.
func tenantFromPrincipal(table authn.PermissionTable) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			p := session.PrincipalFrom(ctx)
			ctx = session.WithTenant(ctx, p)
			if p.Support == nil {
				return next(ctx, req)
			}
			proc := req.Spec().Procedure
			perms := table[proc]
			if slices.Contains(perms, authz.StaffOnly) {
				return next(ctx, req)
			}
			marker := slices.Contains(perms, authz.AnyAuthenticated) || slices.Contains(perms, authz.PersonOnly)
			if marker && proc != authv1connect.AuthServiceWhoamiProcedure {
				return nil, &authz.SupportReadOnlyError{}
			}
			if _, out := supportCallsOut[proc]; out {
				return nil, &authz.SupportReadOnlyError{}
			}
			if p.ReadOnly() {
				ctx = db.WithReadOnly(ctx)
			}
			return next(ctx, req)
		}
	}
}
