package server

import (
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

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
}

func TestOversizeBodyRejected(t *testing.T) {
	h := secure(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			http.Error(w, "too big", http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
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
)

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
	if allowedExternal("https://evil.example/x.css") || !allowedExternal("https://fonts.googleapis.com/css2?family=X") {
		t.Error("allowedExternal wrong")
	}
}
