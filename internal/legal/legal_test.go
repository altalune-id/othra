package legal

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDocuments(t *testing.T) {
	for slug, title := range map[string]string{TermsSlug: "Terms of Service", PrivacySlug: "Privacy Policy"} {
		t.Run(slug, func(t *testing.T) {
			d, err := BySlug(slug)
			require.NoError(t, err)
			assert.Equal(t, slug, d.Slug)
			assert.Equal(t, title, d.Title)
			assert.Equal(t, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), d.UpdatedAt)
			assert.Equal(t, "2026-12-24", d.Version)
			assert.Len(t, d.SHA256, 64)
			assert.Contains(t, d.Source, "## 1.", "the markdown source is kept for the snapshot")
			assert.Contains(t, d.HTML, "<h2>")
			assert.NotContains(t, d.HTML, "---")
			assert.NotContains(t, d.HTML, "altempl")
		})
	}
}

func TestBySlug_Unknown(t *testing.T) {
	_, err := BySlug("cookies")
	assert.True(t, IsUnknownDocumentError(err))
}

func TestRender_DropsRawHTML(t *testing.T) {
	d, err := parse("x", []byte("---\ntitle: X\nupdated: 2026-01-02\n---\n\n<script>alert(1)</script>\n\nhello"))
	require.NoError(t, err)
	assert.NotContains(t, d.HTML, "<script>")
	assert.Contains(t, d.HTML, "hello")
}

func TestSplitFrontmatter(t *testing.T) {
	fm, body, err := splitFrontmatter([]byte("---\ntitle: \"Hi\"\nupdated: 2026-01-02\n---\nbody"))
	require.NoError(t, err)
	assert.Equal(t, "Hi", fm.Title)
	assert.Equal(t, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), fm.Updated)
	assert.Equal(t, "body", string(body))

	_, body, err = splitFrontmatter([]byte("no frontmatter"))
	require.NoError(t, err)
	assert.Equal(t, "no frontmatter", string(body))

	_, _, err = splitFrontmatter([]byte("---\ntitle: X\nnever closed"))
	assert.Error(t, err)
}

func TestUnknownDocumentError(t *testing.T) {
	err := &UnknownDocumentError{Slug: "cookies"}
	assert.Equal(t, `legal: unknown document "cookies"`, err.Error())
	assert.True(t, IsUnknownDocumentError(fmt.Errorf("wrapped: %w", err)))
	assert.False(t, IsUnknownDocumentError(errors.New("other")))
}

func TestParse_UnclosedFrontmatter(t *testing.T) {
	_, err := parse("terms", []byte("---\ntitle: X\n"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "legal: content/terms.md")
}

func TestParse_NeedsAValidUpdatedHeader(t *testing.T) {
	for name, raw := range map[string]string{
		"missing":        "---\ntitle: X\n---\nbody",
		"invalid":        "---\ntitle: X\nupdated: soon\n---\nbody",
		"no frontmatter": "body",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parse("terms", []byte(raw))
			require.Error(t, err)
			assert.Contains(t, err.Error(), "content/terms.md")
			assert.Contains(t, err.Error(), "updated:")
		})
	}
}

func TestSplitFrontmatter_SkipsUnknownAndMalformedLines(t *testing.T) {
	fm, body, err := splitFrontmatter([]byte("---\nno colon here\nauthor: someone\ntitle: 'T'\n---\nbody"))
	require.NoError(t, err)
	assert.Equal(t, "T", fm.Title)
	assert.True(t, fm.Updated.IsZero())
	assert.Equal(t, "body", string(body))
}

func TestService_TermsUpdatedAt(t *testing.T) {
	builtIn := NewService(nil, nil, nil).TermsUpdatedAt()
	terms, err := BySlug(TermsSlug)
	require.NoError(t, err)
	privacy, err := BySlug(PrivacySlug)
	require.NoError(t, err)
	want := terms.UpdatedAt
	if privacy.UpdatedAt.After(want) {
		want = privacy.UpdatedAt
	}
	assert.Equal(t, want, builtIn, "the newer of the two documents")
	assert.False(t, builtIn.IsZero())

	external := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, external, NewService(nil, nil, nil).WithExternalTerms(external).TermsUpdatedAt(), "the configured date wins for external terms")
	assert.True(t, NewService(nil, nil, nil).WithExternalTerms(time.Time{}).TermsUpdatedAt().IsZero(), "external terms without a date are never re-asked")
}

func TestLatest(t *testing.T) {
	a := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	b := a.AddDate(0, 1, 0)
	assert.Equal(t, b, latest(map[string]*Document{"x": {UpdatedAt: a}, "y": {UpdatedAt: b}}))
	assert.True(t, latest(nil).IsZero())
}

// SECURITY: people accept a version; its text must never change under them. Add a line here for every new version.
var publishedVersions = map[string]map[string]string{
	TermsSlug:   {"2026-10-15": "999f9552ffd61276fa5fcda382e3e33a5138e78629b6fd97ab28887ef1782849", "2026-12-24": "a6670499131b1f1b28cbe2399978d18998a4f0ff00d17f066125978de6c0c79b"},
	PrivacySlug: {"2026-10-15": "0096a0eb40eddaf347a7560fe40ed0b5feb3fd916c9dd86249b24c86a364b220", "2026-12-24": "ab9555f55ef00230095f5469fb2ba4077311b6837f7129c269b4099908cad138"},
}

func TestPublishedVersionsAreFrozen(t *testing.T) {
	for _, slug := range []string{TermsSlug, PrivacySlug} {
		d, err := BySlug(slug)
		require.NoError(t, err)
		want, known := publishedVersions[slug][d.Version]
		require.True(t, known, "%s: version %q is new; add it with its SHA-256 %s to publishedVersions", slug, d.Version, d.SHA256)
		assert.Equal(t, want, d.SHA256, "%s: the text of version %q changed; set a new updated: in content/%s.md instead", slug, d.Version, slug)
	}
}

func TestSplitFrontmatter_UpdatedIsTheVersion(t *testing.T) {
	fm, _, err := splitFrontmatter([]byte("---\nupdated: 2026-10-11\n---\nbody"))
	require.NoError(t, err)
	assert.Equal(t, "2026-10-11", fm.Version)

	fm, _, err = splitFrontmatter([]byte("---\nupdated: 2026-10-11T15:00:00Z\n---\nbody"))
	require.NoError(t, err)
	assert.Equal(t, "2026-10-11T15:00:00Z", fm.Version, "a second change on one day")
	assert.Equal(t, time.Date(2026, 10, 11, 15, 0, 0, 0, time.UTC), fm.Updated)

	_, _, err = splitFrontmatter([]byte("---\nupdated: soon\n---\nbody"))
	assert.ErrorContains(t, err, `updated: "soon"`)
}

func TestDocument_WithContact(t *testing.T) {
	for _, slug := range []string{TermsSlug, PrivacySlug} {
		t.Run(slug, func(t *testing.T) {
			d, err := BySlug(slug)
			require.NoError(t, err)
			require.Contains(t, d.Source, contactToken, "the documents name the contact through the token")

			with := d.WithContact("help@example.com").HTML
			assert.NotContains(t, with, contactToken)
			assert.Contains(t, with, `<a class="link" href="mailto:help@example.com">help@example.com</a>`)

			without := d.WithContact("  ").HTML
			assert.NotContains(t, without, contactToken)
			assert.NotContains(t, without, "mailto:")
			assert.Contains(t, without, "<h2>", "only the lines that name a contact go")

			assert.NotContains(t, d.WithContact(`a"<b>@example.com`).HTML, `a"<b>`)
			assert.Contains(t, d.HTML, contactToken, "the shared document is never changed")
		})
	}
}

func TestWithoutContact_DropsEmptySections(t *testing.T) {
	body := []byte("## 1. Kept\n\ntext\n\n## 2. Contact\n\nWrite to %CONTACT%.\n\n## 3. Nested\n\n### a\n\nmore")
	got := string(withoutContact(body))
	assert.NotContains(t, got, "Contact")
	assert.Contains(t, got, "## 1. Kept")
	assert.Contains(t, got, "## 3. Nested", "a section whose only child is a sub-heading keeps its heading")
}

func headingsOf(html string) []string {
	var out []string
	for _, part := range strings.Split(html, "<h2>")[1:] {
		h, _, _ := strings.Cut(part, "</h2>")
		out = append(out, h)
	}
	return out
}

func TestTerms_SectionsAndKeyFacts(t *testing.T) {
	d, err := BySlug(TermsSlug)
	require.NoError(t, err)
	html := d.WithContact("help@example.com").HTML
	assert.Equal(t, []string{
		"1. Who we are", "2. The service", "3. Eligibility and accounts", "4. Your responsibilities for your end users",
		"5. Acceptable use", "6. Your content", "7. Staff access", "8. Limits", "9. Fees", "10. Suspension and termination",
		"11. No warranty", "12. Limitation of liability", "13. Your responsibility to us", "14. Changes to these terms",
		"15. Governing law and disputes", "16. Contact",
	}, headingsOf(html))
	for _, fact := range []string{
		"published in English only", "tick the box", "Republic of Indonesia", "18 years", "IDR 1,000,000", "BPSK",
		"you are the controller", "60 minutes", "read-only", "asks you to accept it the next time you use the console",
		"creating 1 organization and belonging to 5", "5 members", "4 projects", "10 custom roles", "end users are not affected",
	} {
		assert.Contains(t, html, fact)
	}
	assert.NotContains(t, html, "Continued use", "acceptance is the tick, never continued use")
	assert.NotContains(t, html, "operator of this instance")
}

func TestPrivacy_SectionsAndKeyFacts(t *testing.T) {
	d, err := BySlug(PrivacySlug)
	require.NoError(t, err)
	html := d.WithContact("help@example.com").HTML
	assert.Equal(t, []string{
		"1. Who is responsible", "2. What we store", "3. Why we use it", "4. Who receives it",
		"5. Staff access and the activity log", "6. How long we keep it", "7. Where it is stored", "8. Your rights",
		"9. Security and breaches", "10. Cookies", "11. Children", "12. Changes", "13. Contact",
	}, headingsOf(html))
	for _, fact := range []string{
		"published in English only", "Law No. 27 of 2022", "3 x 24 hours", "60 minutes", "Activity page",
		"work for 15 minutes", "after 30 days without use", "at most after 90 days", "for 7 days",
		"after 30 days", "IP address", "Neon", "Railway", "Cloudflare", "Resend", "Google",
		"othra_sid", "othra_last_user", "90 days", "othra_lang", "kept after the account or organization they name is deleted",
		"do not appear there",
	} {
		assert.Contains(t, html, fact)
	}
}
