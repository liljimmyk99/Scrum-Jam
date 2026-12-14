package server

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
	"github.com/liljimmyk99/Scrum-Jam/web"
)

func newTestServer() http.Handler {
	return New(config.Config{Port: "0", Location: time.UTC}).Handler()
}

func TestServesIndex(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Scrum Jam") {
		t.Fatalf("status %d body %q", rec.Code, rec.Body.String())
	}
}

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestStaticRoutes(t *testing.T) {
	const (
		html = "text/html; charset=utf-8"
		json = "application/json"
		page = "Page not found"
	)
	for _, tc := range []struct {
		method, path string
		status       int
		ctype        string // prefix; empty: not checked
		body         string // substring; empty: not checked
	}{
		{"GET", "/", 200, html, "Scrum Jam"},
		{"HEAD", "/", 200, html, ""},
		{"GET", "/index.html", 301, "", ""},
		{"GET", "/room.html", 200, html, ""},
		{"GET", "/archive.html", 200, html, "Past puzzles"},
		{"GET", "/history.html", 200, html, "Team history"},
		{"GET", "/css/theme.css", 200, "text/css", ""},
		{"GET", "/r/ABCDEF", 200, html, ""},
		{"GET", "/healthz", 200, "text/plain", "ok"},
		{"GET", "/nope", 404, html, page},
		{"HEAD", "/nope", 404, html, ""},
		{"GET", "/a/b/c.js", 404, html, page},
		{"GET", "/nope/index.html", 404, html, page},
		{"GET", "/css", 404, html, page},
		{"GET", "/css/", 404, html, page},
		{"GET", "/js/", 404, html, page},
		{"GET", "/js/shared/", 404, html, page},
		{"GET", "/%ff", 404, html, page},
		{"POST", "/nope", 405, "", ""},
		{"POST", "/js/", 405, "", ""},
		{"POST", "/", 405, "", ""},
		{"GET", "/api", 404, json, "not_found"},
		{"GET", "/api/", 404, json, "not_found"},
		{"GET", "/api/nope", 404, json, "not_found"},
		{"POST", "/api/nope", 404, json, "not_found"},
		{"GET", "/api/a/b/c/d", 404, json, "not_found"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newTestServer().ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d", rec.Code, tc.status)
			}
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, tc.ctype) {
				t.Errorf("content type %q, want %q", got, tc.ctype)
			}
			if !strings.Contains(rec.Body.String(), tc.body) {
				t.Errorf("body %q lacks %q", rec.Body.String(), tc.body)
			}
			if rec.Header().Get("Content-Security-Policy") == "" {
				t.Error("no Content-Security-Policy")
			}
		})
	}
}

// The not-found page is shown at any depth, so it may only use absolute paths.
func TestNotFoundPageUsesAbsolutePaths(t *testing.T) {
	b, err := web.Files.ReadFile("404.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`(?:href|src)="([^"]*)"`).FindAllStringSubmatch(string(b), -1) {
		if !strings.HasPrefix(m[1], "/") && !strings.HasPrefix(m[1], "https://") {
			t.Errorf("relative path %q", m[1])
		}
	}
}
