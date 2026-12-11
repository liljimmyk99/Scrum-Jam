package server

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/liljimmyk99/Scrum-Jam/web"
)

func TestThemeServesPalette(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest("GET", "/css/theme.css", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	css := strings.ToLower(rec.Body.String())
	for _, hex := range []string{
		"#0b1220", "#0e1627", "#162033", "#1e2a44", "#2a3857",
		"#e8edf5", "#a9b6cc", "#3b82f6", "#4cbb17", "#ff8a1f", "#a855f7", "#3a4660",
	} {
		if !strings.Contains(css, hex) {
			t.Errorf("theme.css missing %s", hex)
		}
	}
	if !strings.Contains(css, "color-scheme: dark") {
		t.Error("theme.css must set color-scheme: dark")
	}
}

func TestThemeHexOnlyInRoot(t *testing.T) {
	b, err := web.Files.ReadFile("css/theme.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(b)
	end := strings.Index(css, "\n}\n")
	if !strings.HasPrefix(strings.TrimSpace(css[strings.Index(css, ":root"):]), ":root") || end < 0 {
		t.Fatal("cannot find :root block")
	}
	rest := css[end:]
	if m := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`).FindString(rest); m != "" {
		t.Errorf("hard-coded color %s outside :root", m)
	}
}

func TestIndexHasNoInlineStyles(t *testing.T) {
	b, err := web.Files.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := strings.ToLower(string(b))
	if strings.Contains(html, "<style") {
		t.Error("index.html contains a <style> block")
	}
	if regexp.MustCompile(`\sstyle\s*=`).MatchString(html) {
		t.Error("index.html contains an inline style attribute")
	}
	if regexp.MustCompile(`#[0-9a-f]{6}\b`).MatchString(html) {
		t.Error("index.html contains a hard-coded hex color")
	}
}
