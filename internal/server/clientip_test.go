package server

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/liljimmyk99/Scrum-Jam/internal/config"
)

func TestClientIP(t *testing.T) {
	const lo = "127.0.0.1:5000"
	cases := []struct {
		name   string
		remote string
		header []string // CF-Connecting-IP values
		trust  bool
		want   string
	}{
		{"direct IPv4", "198.51.100.7:4000", nil, false, "198.51.100.7"},
		{"trusted", lo, []string{"203.0.113.9"}, true, "203.0.113.9"},
		{"trusted, IPv6 loopback peer", "[::1]:5000", []string{"203.0.113.9"}, true, "203.0.113.9"},
		{"trusted, mapped loopback peer", "[::ffff:127.0.0.1]:5000", []string{"203.0.113.9"}, true, "203.0.113.9"},
		{"not trusted", lo, []string{"203.0.113.9"}, false, "127.0.0.1"},
		{"peer not loopback", "198.51.100.7:4000", []string{"203.0.113.9"}, true, "198.51.100.7"},
		{"no header", lo, nil, true, "127.0.0.1"},
		{"empty", lo, []string{""}, true, "127.0.0.1"},
		{"garbage", lo, []string{"nope"}, true, "127.0.0.1"},
		{"with port", lo, []string{"203.0.113.9:80"}, true, "127.0.0.1"},
		{"bracketed", lo, []string{"[2001:db8::1]"}, true, "127.0.0.1"},
		{"prefix", lo, []string{"203.0.113.0/24"}, true, "127.0.0.1"},
		{"surrounding space", lo, []string{" 203.0.113.9"}, true, "127.0.0.1"},
		{"comma list", lo, []string{"203.0.113.9, 203.0.113.10"}, true, "127.0.0.1"},
		{"two headers", lo, []string{"203.0.113.9", "203.0.113.10"}, true, "127.0.0.1"},
		{"zoned", lo, []string{"fe80::1%eth0"}, true, "127.0.0.1"},
		{"IPv6 /64", lo, []string{"2001:db8:1:2:aaaa:bbbb:cccc:dddd"}, true, "2001:db8:1:2::/64"},
		{"IPv6 same /64", lo, []string{"2001:db8:1:2::1"}, true, "2001:db8:1:2::/64"},
		{"IPv6 other /64", lo, []string{"2001:db8:1:3::1"}, true, "2001:db8:1:3::/64"},
		{"mapped IPv4 header", lo, []string{"::ffff:203.0.113.9"}, true, "203.0.113.9"},
		{"direct IPv6", "[2001:db8:1:2::5]:4000", nil, false, "2001:db8:1:2::/64"},
		{"direct mapped IPv4", "[::ffff:198.51.100.7]:4000", nil, false, "198.51.100.7"},
		{"direct zoned IPv6", "[fe80::1%en0]:4000", nil, false, "fe80::/64"},
		{"no port", "198.51.100.7", nil, false, "198.51.100.7"},
		{"unparseable peer", "@", []string{"203.0.113.9"}, true, "@"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tc.remote
			for _, v := range tc.header {
				r.Header.Add("CF-Connecting-IP", v)
			}
			if got := clientIP(r, tc.trust, netip.Addr{}); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// With TRUSTED_PROXY set, only that peer is trusted, not even loopback.
func TestClientIPTrustedProxy(t *testing.T) {
	proxy := netip.MustParseAddr("172.30.83.2")
	for remote, want := range map[string]string{
		"172.30.83.2:5000":          "203.0.113.9",
		"[::ffff:172.30.83.2]:5000": "203.0.113.9",
		"172.30.83.1:5000":          "172.30.83.1",
		"127.0.0.1:5000":            "127.0.0.1",
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = remote
		r.Header.Set("CF-Connecting-IP", "203.0.113.9")
		if got := clientIP(r, true, proxy); got != want {
			t.Errorf("%s: got %q, want %q", remote, got, want)
		}
	}
}

func TestRateLimitByCloudflareIP(t *testing.T) {
	get := func(h http.Handler, ip string) int {
		req := httptest.NewRequest("GET", "/api/guess-the-word/2026-03-10", strings.NewReader(""))
		req.RemoteAddr = "127.0.0.1:5000"
		req.Header.Set("CF-Connecting-IP", ip)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	for _, trust := range []bool{true, false} {
		// gtwServer builds its own config, so set the flag after the options.
		h := gtwServer(WithRateLimit(30, 1), WithClock(func() time.Time { return fixedNow }),
			func(s *Server) { s.cfg = config.Config{Location: time.UTC, TrustCloudflare: trust} })
		if code := get(h, "203.0.113.9"); code != 200 {
			t.Fatalf("trust=%v first client: %d", trust, code)
		}
		if code := get(h, "203.0.113.9"); code != 429 {
			t.Fatalf("trust=%v first client again: %d", trust, code)
		}
		want := 429 // untrusted: everyone shares the loopback bucket
		if trust {
			want = 200
		}
		if code := get(h, "203.0.113.10"); code != want {
			t.Fatalf("trust=%v second client: %d, want %d", trust, code, want)
		}
	}
}
