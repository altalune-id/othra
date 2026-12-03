package boot

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/internal/kernel/authn"
	"github.com/altalune-id/othra/internal/kernel/ratelimit"
	"github.com/altalune-id/othra/internal/kernel/ratelimit/memory"
	ratelimitredis "github.com/altalune-id/othra/internal/kernel/ratelimit/redis"
	"github.com/altalune-id/othra/internal/web/middleware"
	"github.com/altalune-id/othra/worker"
)

type limiters struct {
	auth ratelimit.Limiter
	// api is nil when the api group is off.
	api     ratelimit.Refunder
	janitor worker.Worker
}

func buildLimiters(cfg config.Config, rdb redis.UniversalClient, log *slog.Logger) (limiters, error) {
	out := limiters{auth: ratelimit.Disabled()}
	r := cfg.RateLimit
	if !r.AnyEnabled() {
		return out, nil
	}
	var limiter ratelimit.Refunder
	switch r.Driver {
	case "", config.RateLimitDriverMemory:
		m := memory.New(r.MaxKeys, memory.WithLogger(log))
		limiter, out.janitor = m, m
	case config.RateLimitDriverRedis:
		if rdb == nil {
			return limiters{}, errors.New("boot: rateLimit.driver is redis but no Redis connection was opened")
		}
		limiter = ratelimitredis.New(rdb, cfg.Redis.KeyPrefix+"rl:")
	default:
		return limiters{}, fmt.Errorf("boot: rateLimit.driver %q is not supported", r.Driver)
	}
	if r.Auth.Enabled {
		out.auth = limiter
	}
	if r.API.Enabled {
		out.api = limiter
	}
	return out, nil
}

const (
	apiLimitedCode = "resource_exhausted"
	mcpLimitedCode = "AUT003"
)

func apiFailedCredentialRule() ratelimit.Rule {
	return ratelimit.Rule{Name: "api-auth-fail-ip", Rate: 20, Per: time.Minute, Burst: 60}
}

func apiPrincipalRule() ratelimit.Rule {
	return ratelimit.Rule{Name: "api-principal", Rate: 600, Per: time.Minute, Burst: 120}
}

// SECURITY: a forged credential flood from one IP stops here, before any key lookup, token verification or database work.
func guardCredentials(h http.Handler, cfg config.Config, lims limiters, code string, log *slog.Logger) http.Handler {
	if h == nil || lims.api == nil {
		return h
	}
	return middleware.CredentialGate{
		Limiter: lims.api, Rule: apiFailedCredentialRule(), ClientIPHeader: cfg.HTTP.ClientIPHeader, Hops: cfg.HTTP.TrustedProxyHops,
		Code: code, Log: log,
	}.Wrap(h)
}

func apiThrottle(svcs *Services) authn.Throttle {
	if svcs.APILimiter == nil {
		return authn.Throttle{}
	}
	return authn.Throttle{Limiter: svcs.APILimiter, Rule: apiPrincipalRule()}
}
