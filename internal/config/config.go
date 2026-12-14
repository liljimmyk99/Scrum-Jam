// Package config reads settings from environment variables.
package config

import (
	"fmt"
	"net/netip"
	"strconv"
	"time"
)

// Config holds the process settings.
type Config struct {
	// Host is HOST, the address to listen on: an IP address or "localhost";
	// default empty (all interfaces).
	Host     string
	Port     string         // PORT, default 8080
	Location *time.Location // TZ, the zone that decides "today's puzzle"; default America/New_York
	// PuzzlesDir is PUZZLES_DIR, a directory holding <game>/YYYY-MM-DD.json
	// puzzle files to read instead of the ones embedded in the binary; default
	// empty (use the embedded files).
	PuzzlesDir string
	// TrustCloudflare is TRUST_CLOUDFLARE=1: take the client IP used for rate
	// limiting from CF-Connecting-IP when the connection comes from cloudflared
	// (TrustedProxy); default off.
	TrustCloudflare bool
	// TrustedProxy is TRUSTED_PROXY, the one address cloudflared connects from;
	// unset (the zero Addr) means any loopback address.
	TrustedProxy netip.Addr
	// RoomsDemo is ROOMS_DEMO=1: offer the test room game (tap the button);
	// default off.
	RoomsDemo bool
	// AuthorToken is AUTHOR_TOKEN, the shared secret for the puzzle authoring
	// page and its APIs; default empty (authoring off, its routes 404). It
	// needs PUZZLES_DIR, the only place puzzles are written.
	AuthorToken string
	// DataDir is DATA_DIR, the directory holding the team history database
	// (scrumjam.db); default empty (history and streaks off).
	DataDir string
	// TeamsTab is TEAMS_TAB=1: let Microsoft Teams and Microsoft 365 hosts
	// frame the pages (CSP frame-ancestors), so the site can be a Teams tab
	// (deploy/teams); default off (no framing at all).
	TeamsTab bool
}

// minAuthorToken is the shortest AUTHOR_TOKEN accepted.
const minAuthorToken = 24

// FromEnv builds a Config from getenv (os.Getenv in production).
func FromEnv(getenv func(string) string) (Config, error) {
	port := getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("PORT must be 1-65535")
	}
	host := getenv("HOST")
	if host != "" && host != "localhost" {
		if _, err := netip.ParseAddr(host); err != nil {
			return Config{}, fmt.Errorf("HOST must be an IP address or localhost")
		}
	}
	tz := getenv("TZ")
	if tz == "" {
		tz = "America/New_York"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return Config{}, fmt.Errorf("TZ is not a known time zone")
	}
	trust := getenv("TRUST_CLOUDFLARE")
	if trust != "" && trust != "0" && trust != "1" {
		return Config{}, fmt.Errorf("TRUST_CLOUDFLARE must be 0 or 1")
	}
	var proxy netip.Addr
	if v := getenv("TRUSTED_PROXY"); v != "" {
		if proxy, err = netip.ParseAddr(v); err != nil || proxy.Zone() != "" {
			return Config{}, fmt.Errorf("TRUSTED_PROXY must be an IP address")
		}
		proxy = proxy.Unmap()
	}
	demo := getenv("ROOMS_DEMO")
	if demo != "" && demo != "0" && demo != "1" {
		return Config{}, fmt.Errorf("ROOMS_DEMO must be 0 or 1")
	}
	teams := getenv("TEAMS_TAB")
	if teams != "" && teams != "0" && teams != "1" {
		return Config{}, fmt.Errorf("TEAMS_TAB must be 0 or 1")
	}
	token := getenv("AUTHOR_TOKEN")
	if token != "" {
		if len(token) < minAuthorToken || len(token) > 256 || !printable(token) {
			return Config{}, fmt.Errorf("AUTHOR_TOKEN must be 24-256 printable ASCII characters without spaces")
		}
		if getenv("PUZZLES_DIR") == "" {
			return Config{}, fmt.Errorf("AUTHOR_TOKEN needs PUZZLES_DIR")
		}
	}
	return Config{TeamsTab: teams == "1", DataDir: getenv("DATA_DIR"), AuthorToken: token, RoomsDemo: demo == "1", Host: host, Port: port, Location: loc, PuzzlesDir: getenv("PUZZLES_DIR"), TrustCloudflare: trust == "1", TrustedProxy: proxy}, nil
}

// printable reports whether s is all visible ASCII (no spaces or controls).
func printable(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] <= ' ' || s[i] > '~' {
			return false
		}
	}
	return true
}
