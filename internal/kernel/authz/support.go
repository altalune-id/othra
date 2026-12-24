package authz

import (
	"strings"

	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/scope"
)

// SupportScopes returns what a support session of mode holds: every read scope, the only mode at launch.
func SupportScopes(_ session.SupportMode) []string {
	var out []string
	for _, n := range scope.Names() {
		if strings.HasSuffix(n, ":read") {
			out = append(out, n)
		}
	}
	return out
}
