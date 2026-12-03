package boot

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/gen/go/org/v1/orgv1connect"
	"github.com/altalune-id/othra/gen/go/project/v1/projectv1connect"
	"github.com/altalune-id/othra/gen/go/resourceserver/v1/resourceserverv1connect"
	"github.com/altalune-id/othra/internal/apikey"
	"github.com/altalune-id/othra/internal/kernel/db"
	"github.com/altalune-id/othra/internal/kernel/ratelimit"
	"github.com/altalune-id/othra/internal/kernel/ratelimit/memory"
	ratelimitredis "github.com/altalune-id/othra/internal/kernel/ratelimit/redis"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/kernel/tokens"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/testutil/fakes"
)

func TestBuildLimiters_OffByDefault(t *testing.T) {
	l, err := buildLimiters(config.Config{}, nil, testLogger())
	require.NoError(t, err)
	assert.Equal(t, ratelimit.Disabled(), l.auth)
	assert.Nil(t, l.janitor, "no store, no janitor")
}

func TestBuildLimiters_AuthOnWithMemory(t *testing.T) {
	for _, driver := range []config.RateLimitDriver{"", config.RateLimitDriverMemory} {
		cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}, RateLimit: config.RateLimitConfig{Driver: driver, MaxKeys: 7, Auth: config.RateLimitGroupConfig{Enabled: true}}}
		l, err := buildLimiters(cfg, nil, testLogger())
		require.NoError(t, err)
		m, ok := l.auth.(*memory.Store)
		require.True(t, ok, "got %T", l.auth)
		assert.Same(t, m, l.janitor, "the janitor sweeps the same store")
	}
}

func TestBuildLimiters_UnknownDriver(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}, RateLimit: config.RateLimitConfig{Driver: "pigeon", Auth: config.RateLimitGroupConfig{Enabled: true}}}
	_, err := buildLimiters(cfg, nil, testLogger())
	assert.ErrorContains(t, err, "rateLimit.driver")
}

func TestBuildLimiters_AuthOnWithRedis(t *testing.T) {
	cfg := redisFeatureConfig()
	client := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	t.Cleanup(func() { _ = client.Close() })
	l, err := buildLimiters(cfg, client, testLogger())
	require.NoError(t, err)
	assert.IsType(t, &ratelimitredis.Store{}, l.auth)
	assert.Nil(t, l.janitor, "redis keys expire by themselves")
}

func TestBuildLimiters_RedisWithoutConnection(t *testing.T) {
	_, err := buildLimiters(redisFeatureConfig(), nil, testLogger())
	assert.ErrorContains(t, err, "redis")
}

func TestBoot_RateLimitOnRedis(t *testing.T) {
	restoreSeams(t)
	calls, _ := stubRedis(t)
	poolDB, _ := newDB(t)
	setupTelemetry = stubTelemetry(nil, nil)
	openPool = func(context.Context, config.PostgresConfig, *slog.Logger) (db.Pool, error) {
		return db.Pool{W: poolDB, R: poolDB}, nil
	}

	app, err := Boot(context.Background(), redisFeatureConfig(), testLogger())
	require.NoError(t, err)
	assert.Equal(t, 1, *calls, "one shared connection")
	assert.IsType(t, &ratelimitredis.Store{}, app.Services.AuthLimiter)
	assert.Contains(t, workerNames(app), "redis-health")
	assert.NotContains(t, workerNames(app), "ratelimit.janitor")
	assert.Len(t, app.Supervisor.Workers(), 8) // the default seven + redis-health
	require.NoError(t, app.Close(context.Background()))
}

func TestBoot_RateLimitAuthEnabled(t *testing.T) {
	restoreSeams(t)
	poolDB, _ := newDB(t)
	setupTelemetry = stubTelemetry(nil, nil)
	openPool = func(context.Context, config.PostgresConfig, *slog.Logger) (db.Pool, error) {
		return db.Pool{W: poolDB, R: poolDB}, nil
	}

	app, err := Boot(context.Background(), config.Config{HTTP: config.HTTPConfig{Addr: ":5150"},
		Postgres:  config.PostgresConfig{DSN: "x"},
		RateLimit: config.RateLimitConfig{Driver: config.RateLimitDriverMemory, MaxKeys: 10, Auth: config.RateLimitGroupConfig{Enabled: true}},
	}, testLogger())
	require.NoError(t, err)
	assert.Contains(t, workerNames(app), "ratelimit.janitor")
	assert.Len(t, app.Supervisor.Workers(), 8) // the default seven + ratelimit.janitor
	assert.IsType(t, &memory.Store{}, app.Services.AuthLimiter)
	require.NoError(t, app.Close(context.Background()))
}

func TestBoot_RateLimitDriverError(t *testing.T) {
	restoreSeams(t)
	poolDB, _ := newDB(t)
	setupTelemetry = stubTelemetry(nil, nil)
	openPool = func(context.Context, config.PostgresConfig, *slog.Logger) (db.Pool, error) {
		return db.Pool{W: poolDB, R: poolDB}, nil
	}
	_, err := Boot(context.Background(), config.Config{HTTP: config.HTTPConfig{Addr: ":5150"},
		Postgres:  config.PostgresConfig{DSN: "x"},
		RateLimit: config.RateLimitConfig{Driver: "pigeon", Auth: config.RateLimitGroupConfig{Enabled: true}},
	}, testLogger())
	assert.ErrorContains(t, err, "rateLimit.driver")
}

func TestAuthLimits(t *testing.T) {
	l := authLimits(config.Config{}, &Services{AuthLimiter: ratelimit.Disabled()})
	assert.Equal(t, ratelimit.Disabled(), l.Limiter)
	assert.Zero(t, l.TrustedProxyHops)

	m := memory.New(1)
	l = authLimits(config.Config{HTTP: config.HTTPConfig{TrustedProxyHops: 2, ClientIPHeader: "X-Real-Ip"}}, &Services{AuthLimiter: m})
	assert.Same(t, m, l.Limiter)
	assert.Equal(t, 2, l.TrustedProxyHops)
	assert.Equal(t, "X-Real-Ip", l.ClientIPHeader)
}

func TestBuildLimiters_APIGroup(t *testing.T) {
	off, err := buildLimiters(config.Config{RateLimit: config.RateLimitConfig{MaxKeys: 7}}, nil, testLogger())
	require.NoError(t, err)
	assert.Nil(t, off.api, "off limits nothing")
	on, err := buildLimiters(config.Config{RateLimit: config.RateLimitConfig{MaxKeys: 7, API: config.RateLimitGroupConfig{Enabled: true}}}, nil, testLogger())
	require.NoError(t, err)
	assert.Same(t, on.janitor, on.api, "the group counts in the shared store")
	assert.Equal(t, ratelimit.Disabled(), on.auth, "each group has its own switch")
}

func gatedServices(t *testing.T, cfg config.Config) (*Services, limiters) {
	t.Helper()
	lims, err := buildLimiters(cfg, nil, testLogger())
	require.NoError(t, err)
	return &Services{
		Orgs:      org.NewService(&fakes.OrgStore{}, fakes.Transactor{}, fakes.NoMemberRoles{}, nil, nil),
		KeyScheme: apikey.NewScheme(""), KeyAuthn: &apikey.Authenticator{}, APILimiter: lims.api,
	}, lims
}

func TestGuardCredentials_ForgedFloodOnMCPIsRefusedBeforeAuthentication(t *testing.T) {
	cfg := config.Config{RateLimit: config.RateLimitConfig{MaxKeys: 100, API: config.RateLimitGroupConfig{Enabled: true}}}
	svcs, lims := gatedServices(t, cfg)
	h := guardCredentials(buildMCPHandler(buildMCPServer(config.MCPConfig{Enabled: true}, svcs, nil), svcs, tokens.Resource{}, nil), cfg, lims, mcpLimitedCode, nil)

	burst := apiFailedCredentialRule().Burst
	for i := range burst + 5 {
		req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		req.Header.Set("Authorization", "Token forged")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if i < burst {
			require.Equal(t, http.StatusUnauthorized, rec.Code, "call %d", i+1)
			continue
		}
		require.Equal(t, http.StatusTooManyRequests, rec.Code, "call %d", i+1)
		require.NotEmpty(t, rec.Header().Get("Retry-After"))
	}
}

func TestGuardCredentials_KeysOnTheClientIPHeader(t *testing.T) {
	cfg := config.Config{
		HTTP:      config.HTTPConfig{ClientIPHeader: "X-Real-Ip"},
		RateLimit: config.RateLimitConfig{MaxKeys: 100, API: config.RateLimitGroupConfig{Enabled: true}},
	}
	svcs, lims := gatedServices(t, cfg)
	h := guardCredentials(buildMCPHandler(buildMCPServer(config.MCPConfig{Enabled: true}, svcs, nil), svcs, tokens.Resource{}, nil), cfg, lims, mcpLimitedCode, nil)
	send := func(ip string) int {
		req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		req.Header.Set("Authorization", "Token forged")
		req.Header.Set("X-Real-Ip", ip)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	for range apiFailedCredentialRule().Burst {
		require.Equal(t, http.StatusUnauthorized, send("198.51.100.1"))
	}
	require.Equal(t, http.StatusTooManyRequests, send("198.51.100.1"))
	assert.Equal(t, http.StatusUnauthorized, send("198.51.100.2"), "another client behind the same edge has its own bucket")
}

func TestGuardCredentials_OffPassesThrough(t *testing.T) {
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	h := guardCredentials(next, config.Config{}, limiters{}, mcpLimitedCode, nil)
	assert.NotNil(t, h)
	assert.Nil(t, guardCredentials(nil, config.Config{}, limiters{api: memory.New(1)}, mcpLimitedCode, nil), "an unmounted surface stays unmounted")
}

func TestGuardCredentials_APIPathsWithoutAuthenticationSpendNothing(t *testing.T) {
	cfg := config.Config{
		RateLimit: config.RateLimitConfig{MaxKeys: 100, API: config.RateLimitGroupConfig{Enabled: true}},
		API:       config.APIConfig{OpenAPI: config.OpenAPIConfig{Enabled: true}},
	}
	svcs, lims := gatedServices(t, cfg)
	h := guardCredentials(buildAPIHandler(svcs, nil, cfg.API, "", testLogger()), cfg, lims, apiLimitedCode, nil)
	send := func(method, path, authorization string) int {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		req.AddCookie(&http.Cookie{Name: session.CookieName, Value: "signed-in"})
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	burst := apiFailedCredentialRule().Burst
	for i := range burst + 5 {
		require.NotEqual(t, http.StatusTooManyRequests, send(http.MethodGet, "/api/docs", ""), "docs call %d", i+1)
		require.NotEqual(t, http.StatusTooManyRequests, send(http.MethodGet, "/api/nope", ""), "unknown path call %d", i+1)
	}

	for i := range burst + 5 {
		code := send(http.MethodPost, "/api"+orgv1connect.OrgServiceGetOrgProcedure, "Token forged")
		if i < burst {
			require.NotEqual(t, http.StatusTooManyRequests, code, "call %d", i+1)
			continue
		}
		require.Equal(t, http.StatusTooManyRequests, code, "call %d", i+1)
	}
}

func TestDeadlineExemptRPCs_WaitOnAThirdParty(t *testing.T) {
	assert.ElementsMatch(t, []string{
		resourceserverv1connect.ResourceServerServiceVerifyResourceServerProcedure,
		projectv1connect.ProjectServiceCompleteProjectLogoUploadProcedure,
	}, deadlineExemptRPCs())
}
