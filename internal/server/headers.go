package server

import (
	"net/http"
	"strings"
	"time"
)

// contentSecurityPolicy allows only our own files plus the Google Fonts
// stylesheet and font files. No inline script or style, no other hosts.
const contentSecurityPolicy = "default-src 'none'; script-src 'self'; " +
	"style-src 'self' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; " +
	"img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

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

// secure wraps h with security headers, a default body cap and a handler
// timeout (not on the WebSocket route: http.TimeoutHandler cannot be
// upgraded, and the socket has its own deadlines). HSTS is deliberately not sent (see docs/security.md).
func secure(h http.Handler) http.Handler {
	timed := http.TimeoutHandler(h, requestTimeout, "request timed out")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("Content-Security-Policy", contentSecurityPolicy)
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("X-Frame-Options", "DENY")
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
