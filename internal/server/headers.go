package server

import (
	"net/http"
	"strings"
	"time"
)

// cspBase allows only our own files plus the Google Fonts stylesheet and font
// files. No inline script or style, no other hosts. frame-ancestors follows.
const cspBase = "default-src 'none'; script-src 'self'; " +
	"style-src 'self' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; " +
	"img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors "

// teamsFrameHosts are the Microsoft Teams and Microsoft 365 hosts a Teams tab
// must let frame it, as Microsoft documents them (tabs/how-to/tab-requirements):
// the new *.cloud.microsoft domain, Teams, the Microsoft 365 app and Outlook.
const teamsFrameHosts = "https://teams.microsoft.com https://*.teams.microsoft.com https://*.cloud.microsoft " +
	"https://*.microsoft365.com https://*.office.com https://outlook.office.com https://outlook.office365.com"

// contentSecurityPolicy is the default: no page may be framed.
const contentSecurityPolicy = cspBase + "'none'"

// teamsContentSecurityPolicy, with TEAMS_TAB=1, lets the Teams hosts above
// (and only those) frame the pages.
const teamsContentSecurityPolicy = cspBase + teamsFrameHosts

const permissionsPolicy = "accelerometer=(), autoplay=(), camera=(), display-capture=(), " +
	"geolocation=(), gyroscope=(), magnetometer=(), microphone=(), midi=(), payment=(), " +
	"publickey-credentials-get=(), usb=(), serial=(), bluetooth=(), hid=(), xr-spatial-tracking=()"

const (
	// defaultMaxBody caps request bodies on every non-GET/HEAD request;
	// handlers may wrap with a stricter limit.
	defaultMaxBody = 4 << 10
	// requestTimeout stays under the 15 s WriteTimeout in cmd/scrumjam.
	requestTimeout = 10 * time.Second
)

// isSocket reports whether r is for a room's WebSocket route.
func isSocket(r *http.Request) bool {
	rest, ok := strings.CutPrefix(r.URL.Path, "/api/rooms/")
	code, ws := strings.CutSuffix(rest, "/ws")
	return ok && ws && !strings.Contains(code, "/") && r.Method == http.MethodGet
}

// neverFramed reports whether path stays unframeable even with TEAMS_TAB=1:
// the puzzle authoring page and its APIs have no business inside Teams.
func neverFramed(path string) bool {
	return path == "/author.html" || path == "/author" || strings.HasPrefix(path, "/api/author/") || path == "/api/author"
}

// secure wraps h with security headers, a default body cap and a handler
// timeout (not on the WebSocket route: http.TimeoutHandler cannot be
// upgraded, and the socket has its own deadlines). HSTS is deliberately not sent (see docs/security.md).
// With teams set (TEAMS_TAB=1) the pages may be framed by the Teams hosts and
// X-Frame-Options, which cannot name an allowlist, is left out; otherwise
// nothing may frame them and X-Frame-Options: DENY backs that up.
func secure(h http.Handler, teams bool) http.Handler {
	timed := http.TimeoutHandler(h, requestTimeout, "request timed out")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		if teams && !neverFramed(r.URL.Path) {
			hd.Set("Content-Security-Policy", teamsContentSecurityPolicy)
		} else {
			hd.Set("Content-Security-Policy", contentSecurityPolicy)
			hd.Set("X-Frame-Options", "DENY")
		}
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("Referrer-Policy", "no-referrer")
		hd.Set("Permissions-Policy", permissionsPolicy)
		hd.Set("Cross-Origin-Opener-Policy", "same-origin")
		hd.Set("Cross-Origin-Resource-Policy", "same-origin")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			hd.Set("Cache-Control", "no-store")
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, defaultMaxBody)
		}
		if isSocket(r) {
			h.ServeHTTP(w, r)
			return
		}
		timed.ServeHTTP(w, r)
	})
}
