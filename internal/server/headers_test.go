package server

import (
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
	"github.com/liljimmyk99/Scrum-Jam/web"
)

func TestSecurityHeaders(t *testing.T) {
	h := gtwServer()
	cases := []struct {
		name, path string
		api        bool
	}{
		{"index", "/", false},
		{"css", "/css/theme.css", false},
		{"healthz", "/healthz", false},
		{"404", "/nope", false},
		{"api json", "/api/guess-the-word/2026-03-10", true},
		{"api 404", "/api/nope", true},
	}
	want := map[string]string{
		"Content-Security-Policy":      contentSecurityPolicy,
		"X-Content-Type-Options":       "nosniff",
		"X-Frame-Options":              "DENY",
		"Referrer-Policy":              "no-referrer",
		"Permissions-Policy":           permissionsPolicy,
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Cross-Origin-Resource-Policy": "same-origin",
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", c.path, nil))
			for k, v := range want {
				if got := rec.Header().Get(k); got != v {
					t.Errorf("%s = %q, want %q", k, got, v)
				}
			}
			cc := rec.Header().Get("Cache-Control")
			if c.api && cc != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", cc)
			}
			if !c.api && cc == "no-store" {
				t.Errorf("non-API path got no-store")
			}
			if rec.Header().Get("Strict-Transport-Security") != "" {
				t.Error("HSTS must not be sent by the app")
			}
		})
	}
	for _, p := range []string{"camera=()", "microphone=()", "geolocation=()", "payment=()", "usb=()"} {
		if !strings.Contains(permissionsPolicy, p) {
			t.Errorf("Permissions-Policy missing %s", p)
		}
	}
}

func TestCSPStrict(t *testing.T) {
	for _, bad := range []string{"unsafe-inline", "unsafe-eval", "*", "http:", "data: ", "blob:"} {
		if strings.Contains(contentSecurityPolicy, bad) {
			t.Errorf("CSP contains %q", bad)
		}
	}
	hosts := regexp.MustCompile(`https?://[^\s;]+`).FindAllString(contentSecurityPolicy, -1)
	for _, h := range hosts {
		if h != "https://fonts.googleapis.com" && h != "https://fonts.gstatic.com" {
			t.Errorf("unexpected CSP host %q", h)
		}
	}
	if len(hosts) != 2 {
		t.Errorf("hosts = %v, want the two Google Fonts hosts", hosts)
	}
	if !strings.HasSuffix(contentSecurityPolicy, "frame-ancestors 'none'") {
		t.Errorf("default CSP must forbid framing: %q", contentSecurityPolicy)
	}
}

// teamsHost matches the only frame-ancestors sources allowed with TEAMS_TAB=1:
// https, and a Microsoft host named in Microsoft's tab requirements.
var teamsHost = regexp.MustCompile(`^https://(teams\.microsoft\.com|\*\.teams\.microsoft\.com|\*\.cloud\.microsoft|\*\.microsoft365\.com|\*\.office\.com|outlook\.office\.com|outlook\.office365\.com)$`)

func TestTeamsCSP(t *testing.T) {
	// Only frame-ancestors differs from the default policy.
	base, ancestors, ok := strings.Cut(teamsContentSecurityPolicy, "frame-ancestors ")
	if !ok || base+"frame-ancestors 'none'" != contentSecurityPolicy {
		t.Fatalf("teams CSP differs beyond frame-ancestors: %q", teamsContentSecurityPolicy)
	}
	srcs := strings.Fields(ancestors)
	if len(srcs) == 0 {
		t.Fatal("no frame-ancestors")
	}
	for _, s := range srcs {
		if !teamsHost.MatchString(s) {
			t.Errorf("unexpected frame ancestor %q", s)
		}
	}
	for _, bad := range []string{"unsafe-inline", "unsafe-eval", "http:", "'self'", ";"} {
		if strings.Contains(ancestors, bad) {
			t.Errorf("frame-ancestors contains %q", bad)
		}
	}
}

func TestTeamsTabHeaders(t *testing.T) {
	h := New(config.Config{Port: "0", Location: time.UTC, TeamsTab: true, AuthorToken: "abcdefghijklmnopqrstuvwx", PuzzlesDir: t.TempDir()}).Handler()
	for _, p := range []string{"/", "/r/ABCDEF", "/css/theme.css", "/api/today", "/nope"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if got := rec.Header().Get("Content-Security-Policy"); got != teamsContentSecurityPolicy {
			t.Errorf("%s: CSP = %q", p, got)
		}
		if got := rec.Header().Get("X-Frame-Options"); got != "" {
			t.Errorf("%s: X-Frame-Options = %q, want none (it cannot name an allowlist)", p, got)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: other headers missing", p)
		}
	}
	// The authoring page and its APIs are never framed.
	for _, p := range []string{"/author.html", "/api/author/queue", "/api/author"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if got := rec.Header().Get("Content-Security-Policy"); got != contentSecurityPolicy {
			t.Errorf("%s: CSP = %q, want the default", p, got)
		}
		if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
			t.Errorf("%s: X-Frame-Options = %q", p, got)
		}
	}
}

func TestOversizeBodyRejected(t *testing.T) {
	h := secure(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			http.Error(w, "too big", http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}), false)
	post := func(n int) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/x", strings.NewReader(strings.Repeat("a", n))))
		return rec.Code
	}
	if c := post(defaultMaxBody); c != http.StatusNoContent {
		t.Errorf("at limit: %d", c)
	}
	if c := post(defaultMaxBody + 1); c != http.StatusRequestEntityTooLarge {
		t.Errorf("over limit: %d", c)
	}
}

func TestStaticRoutesGetHeadOnly(t *testing.T) {
	h := newTestServer()
	for _, m := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(m, "/", strings.NewReader("x")))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /: %d", m, rec.Code)
		}
	}
}

var (
	bannedJS = []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval(", "new Function"}

	scriptTag   = regexp.MustCompile(`(?is)<script\b([^>]*)>`)
	srcAttr     = regexp.MustCompile(`(?is)\bsrc\s*=\s*("([^"]*)"|'([^']*)'|([^\s>]+))`)
	styleBlock  = regexp.MustCompile(`(?i)<style\b`)
	styleAttr   = regexp.MustCompile(`(?is)<[a-z][^>]*\sstyle\s*=`)
	onAttr      = regexp.MustCompile(`(?is)<[a-z][^>]*\son[a-z]+\s*=`)
	linkTag     = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	hrefAttr    = regexp.MustCompile(`(?is)\bhref\s*=\s*("([^"]*)"|'([^']*)'|([^\s>]+))`)
	relStyle    = regexp.MustCompile(`(?is)\brel\s*=\s*["']?[^"'>]*stylesheet`)
	externalURL = regexp.MustCompile(`(?i)^(https?:)?//`)
	anchorTag   = regexp.MustCompile(`(?is)<a\b[^>]*>`)
	targetBlank = regexp.MustCompile(`(?is)\btarget\s*=\s*["']?_blank\b`)
	relNoopener = regexp.MustCompile(`(?is)\brel\s*=\s*["'][^"']*\bnoopener\b`)
)

// externalLinkOK reports whether an <a> tag to another site opens outside the
// page: inside a Teams tab a link must not replace the tab with a site Teams
// does not know, and the new window must not get a handle on ours.
func externalLinkOK(tag string) bool {
	u, ok := attrValue(hrefAttr, tag)
	if !ok || !externalURL.MatchString(u) {
		return true
	}
	return targetBlank.MatchString(tag) && relNoopener.MatchString(tag)
}

func attrValue(re *regexp.Regexp, s string) (string, bool) {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	return m[2] + m[3] + m[4], true
}

func allowedExternal(u string) bool {
	return strings.HasPrefix(u, "https://fonts.googleapis.com/")
}

// TestFrontEndHasNoUnsafePatterns keeps the strict CSP honest: user text is
// written with textContent and nothing needs inline script/style.
func TestFrontEndHasNoUnsafePatterns(t *testing.T) {
	n := 0
	err := fs.WalkDir(web.Files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		isJS := strings.HasSuffix(p, ".js") || strings.HasSuffix(p, ".mjs")
		isHTML := strings.HasSuffix(p, ".html")
		if !isJS && !isHTML {
			return nil
		}
		n++
		b, err := fs.ReadFile(web.Files, p)
		if err != nil {
			return err
		}
		src := string(b)
		for _, bad := range bannedJS {
			if strings.Contains(src, bad) {
				t.Errorf("%s contains %q", p, bad)
			}
		}
		if !isHTML {
			return nil
		}
		for _, m := range scriptTag.FindAllStringSubmatch(src, -1) {
			u, ok := attrValue(srcAttr, m[1])
			if !ok {
				t.Errorf("%s: inline <script> (no src)", p)
				continue
			}
			if externalURL.MatchString(u) {
				t.Errorf("%s: external script %q", p, u)
			}
		}
		if styleBlock.MatchString(src) {
			t.Errorf("%s: <style> block", p)
		}
		if styleAttr.MatchString(src) {
			t.Errorf("%s: inline style= attribute", p)
		}
		if onAttr.MatchString(src) {
			t.Errorf("%s: inline on*= event handler", p)
		}
		for _, a := range anchorTag.FindAllString(src, -1) {
			if !externalLinkOK(a) {
				t.Errorf("%s: external link without target=_blank rel=noopener: %s", p, a)
			}
		}
		for _, l := range linkTag.FindAllString(src, -1) {
			u, ok := attrValue(hrefAttr, l)
			if !ok || !externalURL.MatchString(u) {
				continue
			}
			if relStyle.MatchString(l) && !allowedExternal(u) {
				t.Errorf("%s: external stylesheet %q", p, u)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no .js/.html files scanned")
	}
}

func TestScanFlagsBadHTML(t *testing.T) {
	bad := []string{
		`<script>alert(1)</script>`,
		`<div style="x:y">`,
		`<a onclick="x()">`,
		`<style>a{}</style>`,
	}
	for _, s := range bad {
		flagged := false
		for _, m := range scriptTag.FindAllStringSubmatch(s, -1) {
			if _, ok := attrValue(srcAttr, m[1]); !ok {
				flagged = true
			}
		}
		flagged = flagged || styleBlock.MatchString(s) || styleAttr.MatchString(s) || onAttr.MatchString(s)
		if !flagged {
			t.Errorf("not flagged: %s", s)
		}
	}
	for tag, want := range map[string]bool{
		`<a href="/archive.html">`:                                     true,
		`<a href="https://example.com/">`:                              false,
		`<a href="https://example.com/" target="_blank">`:              false,
		`<a href="//example.com/" target="_blank" rel="noopener">`:     true,
		`<a target=_blank rel="noreferrer noopener" href="https://x">`: true,
	} {
		if externalLinkOK(tag) != want {
			t.Errorf("externalLinkOK(%s) != %v", tag, want)
		}
	}
	if allowedExternal("https://evil.example/x.css") || !allowedExternal("https://fonts.googleapis.com/css2?family=X") {
		t.Error("allowedExternal wrong")
	}
}
