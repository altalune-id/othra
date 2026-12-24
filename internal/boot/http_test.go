package boot

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/internal/apikey"
	"github.com/altalune-id/othra/internal/auth"
	"github.com/altalune-id/othra/internal/kernel"
	"github.com/altalune-id/othra/internal/kernel/capabilities"
	"github.com/altalune-id/othra/internal/kernel/db"
	"github.com/altalune-id/othra/internal/legal"
	"github.com/altalune-id/othra/internal/oauth/hosted"
	"github.com/altalune-id/othra/internal/oauth/oidc"
	"github.com/altalune-id/othra/internal/testutil/fakes"
	"github.com/altalune-id/othra/internal/user"
	"github.com/altalune-id/othra/internal/web"
	"github.com/altalune-id/othra/internal/web/layout"
)

func TestHTTPConfig(t *testing.T) {
	c := httpConfig(config.HTTPConfig{Addr: ":8080"})
	assert.Equal(t, "http", c.Name)
	assert.Equal(t, ":8080", c.Addr)
}

func TestBuildHTTPHandler_ServesPages(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTPConfig{BasePath: "/app"}}
	h := buildHTTPHandler(httpSurfaces{basePath: "/app", routes: buildRoutes(cfg, nil, nil, nil, nil)})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/app/terms", nil))
	assert.Equal(t, http.StatusOK, rec.Code)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/app/", nil))
	assert.Equal(t, http.StatusFound, rec.Code)
}

func TestBuildHTTPHandler_BrandsUnknownPathsAndKeeps405(t *testing.T) {
	users := &user.Service{}
	local := &Services{Caps: capabilities.Capabilities{LocalLogin: true}, Auth: &auth.Service{}, Users: users, Legal: legal.NewService(users, legal.NewStore(db.Pool{}, "", ""), fakes.Transactor{})}
	for _, svcs := range []*Services{nil, local} {
		for _, base := range []string{"", "/app"} {
			cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150", BasePath: base}}
			name := fmt.Sprintf("local=%t base=%q", svcs != nil, base)

			rec := serveRoutes(cfg, svcs, http.MethodGet, base+"/nope")
			assert.Equal(t, http.StatusNotFound, rec.Code, name)
			assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"), name)
			assert.Contains(t, rec.Body.String(), "Page not found", name)
			assert.Contains(t, rec.Body.String(), "Go to the console", "%s: an unknown page offers a way back", name)
			assert.NotContains(t, rec.Body.String(), "404 page not found", name)

			rec = serveRoutes(cfg, svcs, http.MethodGet, base+"/favicon.ico")
			assert.Equal(t, http.StatusFound, rec.Code, name)
			assert.Equal(t, base+"/static/favicon.ico", rec.Header().Get("Location"), name)
		}
	}
	rec := serveRoutes(config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}}, local, http.MethodGet, "/logout")
	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, "a wrong method on a real route keeps its 405")
	assert.Equal(t, "POST", rec.Header().Get("Allow"))
}

func serveRoutes(cfg config.Config, svcs *Services, method, path string) *httptest.ResponseRecorder {
	h := buildHTTPHandler(httpSurfaces{basePath: cfg.HTTP.BasePath, routes: buildRoutes(cfg, svcs, nil, nil, nil)})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestBuildRoutes_TermsOverride(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}, Compliance: config.ComplianceConfig{TermsURL: "https://example.com/t"}}
	rec := serveRoutes(cfg, nil, http.MethodGet, "/terms")
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, "https://example.com/t", rec.Header().Get("Location"))
}

func TestBuildRoutes_WelcomeFollowsFlag(t *testing.T) {
	users := &user.Service{}
	svcs := &Services{Caps: capabilities.Capabilities{LocalLogin: true}, Auth: &auth.Service{}, Users: users, Legal: legal.NewService(users, legal.NewStore(db.Pool{}, "", ""), fakes.Transactor{})}
	cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}}
	assert.Equal(t, http.StatusNotFound, serveRoutes(cfg, svcs, http.MethodGet, "/welcome").Code)

	cfg.Compliance.RequireAcceptance = true
	assert.Equal(t, http.StatusSeeOther, serveRoutes(cfg, svcs, http.MethodGet, "/welcome").Code, "anonymous goes to /login")
}

func TestBuildRoutes_LoginOnlyWithLocalLogin(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}}
	assert.Equal(t, http.StatusNotFound, serveRoutes(cfg, nil, http.MethodGet, "/login").Code)
	assert.Equal(t, http.StatusNotFound, serveRoutes(cfg, nil, http.MethodPost, "/logout").Code)

	assert.Equal(t, http.StatusNotFound, serveRoutes(cfg, nil, http.MethodGet, "/forgot-password").Code)

	svcs := &Services{Caps: capabilities.Capabilities{LocalLogin: true}, Auth: &auth.Service{}, Resets: auth.NewResets(auth.ResetDeps{})}
	assert.Equal(t, http.StatusOK, serveRoutes(cfg, svcs, http.MethodGet, "/login").Code)
	assert.Contains(t, serveRoutes(cfg, svcs, http.MethodGet, "/login").Body.String(), "Forgot password?")
	assert.Equal(t, http.StatusOK, serveRoutes(cfg, svcs, http.MethodGet, "/forgot-password").Code)
}

func TestAPIChain(t *testing.T) {
	local := &Services{Caps: capabilities.Capabilities{LocalLogin: true}, KeyAuthn: &apikey.Authenticator{}, Auth: &auth.Service{}}
	chain := apiChain(local)
	require.Len(t, chain, 2)
	assert.IsType(t, &apikey.Authenticator{}, chain[0])
	assert.IsType(t, auth.SessionAuthenticator{}, chain[1])

	basic := &Services{Caps: capabilities.Capabilities{BasicAuth: true}, KeyAuthn: &apikey.Authenticator{}, Auth: &auth.Service{}}
	chain = apiChain(basic)
	require.Len(t, chain, 2)
	assert.IsType(t, auth.BasicAuthenticator{}, chain[1])
}

func TestBuildCrossOrigin(t *testing.T) {
	cop, err := buildCrossOrigin("https://othra.example.com/app", hosted.CrossSitePOSTs("/app"))
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/x", nil)
	req.Host = "internal:8080"
	req.Header.Set("Origin", "https://othra.example.com")
	assert.NoError(t, cop.Check(req))
	req.Header.Set("Origin", "https://evil.example")
	assert.Error(t, cop.Check(req))

	req = httptest.NewRequest(http.MethodPost, "/app/p/acme/oauth2/authorize", nil)
	req.Header.Set("Origin", "https://evil.example")
	assert.NoError(t, cop.Check(req), "a relying party posts the authorize request from its own origin")
	req = httptest.NewRequest(http.MethodPost, "/app/p/acme/oauth2/end-session", nil)
	req.Header.Set("Origin", "https://evil.example")
	assert.NoError(t, cop.Check(req), "RPL §2: and the logout request")
	cop, err = buildCrossOrigin("https://othra.example.com/app", oidc.CrossSitePOSTs("/app"))
	require.NoError(t, err)
	for _, path := range []string{"/app/p/acme/oauth2/token", "/app/p/acme/oauth2/userinfo"} {
		req = httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("Origin", "https://evil.example")
		assert.NoError(t, cop.Check(req), "%s carries no cookie, so a browser app may call it", path)
	}
	req = httptest.NewRequest(http.MethodPost, "/app/p/acme/login", nil)
	req.Header.Set("Origin", "https://evil.example")
	assert.Error(t, cop.Check(req))

	cop, err = buildCrossOrigin("", nil)
	require.NoError(t, err)
	assert.NotNil(t, cop)
}

func TestWarnSampleLegal(t *testing.T) {
	prod := config.Config{Env: config.EnvProduction}
	cloud := config.Config{Env: config.EnvProduction, Mode: config.ModeCloud}
	set := prod
	set.Compliance = config.ComplianceConfig{TermsURL: "https://example.com/terms", PrivacyURL: "https://example.com/privacy"}
	dev := config.Config{Env: config.EnvDevelopment}

	tests := []struct {
		name    string
		cfg     config.Config
		serving bool
		want    string
	}{
		{name: "production, both empty", cfg: prod, serving: true, want: "missing=\"compliance.termsURL compliance.privacyURL\""},
		{name: "production, both set", cfg: set, serving: true},
		{name: "cloud serves the built-in documents on purpose", cfg: cloud, serving: true},
		{name: "development", cfg: dev, serving: true},
		{name: "not serving http (mcp stdio, set-password)", cfg: prod, serving: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, buf := bufferLogger()
			warnSampleLegal(tt.cfg, log, tt.serving)
			if tt.want == "" {
				assert.Empty(t, buf.String())
				return
			}
			assert.Equal(t, 1, strings.Count(buf.String(), "level=WARN"))
			assert.Contains(t, buf.String(), "boot: serving the built-in terms/privacy, which name altalune.id; set compliance.termsURL and compliance.privacyURL")
			assert.Contains(t, buf.String(), tt.want)
		})
	}
}

func TestWarnSampleLegal_NamesOnlyTheMissingKey(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}, Env: config.EnvProduction, Compliance: config.ComplianceConfig{TermsURL: "https://example.com/terms"}}
	log, buf := bufferLogger()
	warnSampleLegal(cfg, log, true)
	assert.Contains(t, buf.String(), "missing=compliance.privacyURL")
}

func TestBuildLegal_TermsDate(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}}
	builtIn := buildLegal(kernel.Kernel{}, cfg, nil).TermsUpdatedAt()
	assert.False(t, builtIn.IsZero(), "the built-in documents carry a date")

	cfg.Compliance.TermsURL = "https://legal.example.com/terms"
	cfg.Compliance.TermsUpdatedAt = "2027-01-02"
	assert.Equal(t, time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC), buildLegal(kernel.Kernel{}, cfg, nil).TermsUpdatedAt())
}

func TestConsentData(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}}
	cfg.Compliance.RequireAcceptance = true
	cfg.Compliance.PrivacyURL = "https://legal.example.com/privacy"
	assert.Equal(t, layout.ConsentData{PrivacyURL: "https://legal.example.com/privacy", Required: true}, consentData(cfg))
}

func TestBuildRoutes_InviteOnlyWithLocalLogin(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}}
	assert.Equal(t, http.StatusNotFound, serveRoutes(cfg, nil, http.MethodGet, "/invite").Code)
	svcs := &Services{Caps: capabilities.Capabilities{LocalLogin: true}, Auth: &auth.Service{}}
	assert.Equal(t, http.StatusBadRequest, serveRoutes(cfg, svcs, http.MethodGet, "/invite").Code, "no invite cookie")
}

func TestBuildLegal_AnyCustomURLKeepsNoHistory(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTPConfig{Addr: ":5150"}}
	cfg.Compliance.PrivacyURL = "https://legal.example.com/privacy"
	l := buildLegal(kernel.Kernel{}, cfg, nil)
	require.NoError(t, l.Publish(t.Context()), "nothing is snapshotted, so no database is touched")
	assert.True(t, l.TermsUpdatedAt().IsZero(), "custom terms are re-asked only by compliance.termsUpdatedAt")
}

func TestHostedImageBases_OnlyWithStorage(t *testing.T) {
	assert.Nil(t, hostedImageBases(config.StorageConfig{PublicBaseURL: "https://files.example.com"}), "no driver, no logos")
	assert.Equal(t, []string{"https://files.example.com"}, hostedImageBases(config.StorageConfig{Driver: config.StorageDriverS3, PublicBaseURL: "https://files.example.com"}))
}

func TestBuildRoutes_StaticURLsAreVersionedAndImmutable(t *testing.T) {
	if web.StaticVersion("app.css") == "" && os.Getenv("CI") == "" {
		t.Skip("internal/web/static/app.css is not built; run make web")
	}
	cfg := config.Config{HTTP: config.HTTPConfig{BasePath: "/app"}}
	h := buildHTTPHandler(httpSurfaces{basePath: "/app", routes: buildRoutes(cfg, nil, nil, nil, nil)})
	page := httptest.NewRecorder()
	h.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/app/terms", nil))
	require.Equal(t, http.StatusOK, page.Code)

	urls := regexp.MustCompile(`"(/app/static/[^"?]+)(\?v=[0-9a-f]+)?"`).FindAllStringSubmatch(page.Body.String(), -1)
	require.NotEmpty(t, urls)
	for _, m := range urls {
		require.NotEmpty(t, m[2], "%s has no ?v=: the page kit lost its Version", m[1])
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, m[1]+m[2], nil))
		assert.Equal(t, http.StatusOK, rec.Code, m[1])
		assert.Equal(t, "public, max-age=31536000, immutable", rec.Header().Get("Cache-Control"), m[1])
	}
}
