package legal

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/altalune-id/othra/internal/web"
	"github.com/altalune-id/othra/internal/web/layout"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestLegalPages(t *testing.T) {
	for _, base := range []string{"", "/app"} {
		srv := web.NewServer(web.ServerOpts{BasePath: base, Routes: []web.Registrar{NewWeb(WebOpts{Kit: layout.Kit{BasePath: base}})}})
		for path, title := range map[string]string{"/terms": "Terms of Service", "/privacy": "Privacy Policy"} {
			t.Run(base+path, func(t *testing.T) {
				rec := get(t, srv, base+path)
				assert.Equal(t, http.StatusOK, rec.Code)
				assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
				assert.Contains(t, rec.Body.String(), "<title>"+title)
				assert.Contains(t, rec.Body.String(), `href="`+base+`/static/app.css"`)
				assert.Contains(t, rec.Body.String(), "<h2>")
			})
		}
	}
}

func TestLegalPages_URLOverride(t *testing.T) {
	srv := web.NewServer(web.ServerOpts{Routes: []web.Registrar{NewWeb(WebOpts{
		TermsURL:   "https://example.com/terms",
		PrivacyURL: "https://example.com/privacy",
	})}})

	rec := get(t, srv, "/terms")
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, "https://example.com/terms", rec.Header().Get("Location"))

	rec = get(t, srv, "/privacy")
	assert.Equal(t, http.StatusFound, rec.Code)
	assert.Equal(t, "https://example.com/privacy", rec.Header().Get("Location"))
}

func TestLegalPages_NameTheContact(t *testing.T) {
	srv := web.NewServer(web.ServerOpts{Routes: []web.Registrar{NewWeb(WebOpts{ContactEmail: "help@example.com"})}})
	for _, path := range []string{"/terms", "/privacy"} {
		body := get(t, srv, path).Body.String()
		assert.NotContains(t, body, contactToken, path)
		assert.Contains(t, body, `class="link" href="mailto:help@example.com"`, path)
	}

	srv = web.NewServer(web.ServerOpts{Routes: []web.Registrar{NewWeb(WebOpts{})}})
	for _, path := range []string{"/terms", "/privacy"} {
		body := get(t, srv, path).Body.String()
		assert.NotContains(t, body, contactToken, path)
		assert.NotContains(t, body, "mailto:", path)
	}
}

func TestLegalPages_CompanyAndContact(t *testing.T) {
	srv := web.NewServer(web.ServerOpts{Routes: []web.Registrar{NewWeb(WebOpts{Company: "Example <Ltd>", ContactEmail: "legal@example.com"})}})
	for _, path := range []string{"/terms", "/privacy"} {
		body := get(t, srv, path).Body.String()
		assert.Contains(t, body, `<dt class="text-base-content/70">Operated by</dt><dd class="break-words">Example &lt;Ltd&gt;</dd>`, path)
		assert.Contains(t, body, `<dd><a class="link break-all" href="mailto:legal@example.com">legal@example.com</a></dd>`, path)
	}

	only := web.NewServer(web.ServerOpts{Routes: []web.Registrar{NewWeb(WebOpts{ContactEmail: "legal@example.com"})}})
	body := get(t, only, "/terms").Body.String()
	assert.NotContains(t, body, "Operated by", "no company, no empty row")
	assert.Contains(t, body, "mailto:legal@example.com")

	none := get(t, web.NewServer(web.ServerOpts{Routes: []web.Registrar{NewWeb(WebOpts{})}}), "/terms").Body.String()
	assert.NotContains(t, none, "<dl", "neither set: no contact block")
}
