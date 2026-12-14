package config

import "testing"

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := FromEnv(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Host != "" || c.Port != "8080" || c.Location.String() != "America/New_York" || c.PuzzlesDir != "" || c.TrustCloudflare || c.RoomsDemo || c.AuthorToken != "" || c.DataDir != "" || c.TeamsTab {
		t.Fatalf("got %+v", c)
	}
}

func TestOverrides(t *testing.T) {
	c, err := FromEnv(env(map[string]string{"PORT": "9000", "TZ": "Asia/Tokyo", "PUZZLES_DIR": "/srv/puzzles", "DATA_DIR": "/data"}))
	if err != nil || c.Port != "9000" || c.Location.String() != "Asia/Tokyo" || c.PuzzlesDir != "/srv/puzzles" || c.DataDir != "/data" {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestHost(t *testing.T) {
	for _, h := range []string{"127.0.0.1", "0.0.0.0", "::1", "::", "localhost"} {
		c, err := FromEnv(env(map[string]string{"HOST": h}))
		if err != nil || c.Host != h {
			t.Errorf("HOST=%q: got %q, %v", h, c.Host, err)
		}
	}
}

func TestTrustCloudflare(t *testing.T) {
	for v, want := range map[string]bool{"": false, "0": false, "1": true} {
		c, err := FromEnv(env(map[string]string{"TRUST_CLOUDFLARE": v}))
		if err != nil || c.TrustCloudflare != want {
			t.Errorf("TRUST_CLOUDFLARE=%q: got %v, %v", v, c.TrustCloudflare, err)
		}
	}
}

func TestInvalid(t *testing.T) {
	for _, m := range []map[string]string{{"ROOMS_DEMO": "yes"}, {"TEAMS_TAB": "true"}, {"TRUST_CLOUDFLARE": "true"}, {"TRUST_CLOUDFLARE": " 1"}, {"HOST": "example.com"}, {"HOST": "127.0.0.1:8380"}, {"HOST": "[::1]"}, {"HOST": " 127.0.0.1"}, {"PORT": "abc"}, {"PORT": "0"}, {"PORT": "70000"}, {"TZ": "Nowhere/Land"}} {
		if _, err := FromEnv(env(m)); err == nil {
			t.Errorf("%v: expected error", m)
		}
	}
}

func TestTrustedProxy(t *testing.T) {
	c, err := FromEnv(env(map[string]string{"TRUSTED_PROXY": "172.30.83.2"}))
	if err != nil || c.TrustedProxy.String() != "172.30.83.2" {
		t.Fatalf("got %+v, %v", c, err)
	}
	for _, v := range []string{"nope", "172.30.83.0/24", "fe80::1%eth0"} {
		if _, err := FromEnv(env(map[string]string{"TRUSTED_PROXY": v})); err == nil {
			t.Errorf("%q: expected error", v)
		}
	}
}

func TestRoomsDemo(t *testing.T) {
	c, err := FromEnv(env(map[string]string{"ROOMS_DEMO": "1"}))
	if err != nil || !c.RoomsDemo {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestTeamsTab(t *testing.T) {
	c, err := FromEnv(env(map[string]string{"TEAMS_TAB": "1"}))
	if err != nil || !c.TeamsTab {
		t.Fatalf("got %+v, %v", c, err)
	}
	c, err = FromEnv(env(nil))
	if err != nil || c.TeamsTab {
		t.Fatalf("default: got %+v, %v", c, err)
	}
}

func TestAuthorToken(t *testing.T) {
	tok := "abcdefghijklmnopqrstuvwx"
	c, err := FromEnv(env(map[string]string{"AUTHOR_TOKEN": tok, "PUZZLES_DIR": "/srv/puzzles", "DATA_DIR": "/data"}))
	if err != nil || c.AuthorToken != tok {
		t.Fatalf("got %+v, %v", c, err)
	}
	for _, m := range []map[string]string{
		{"AUTHOR_TOKEN": tok},                                 // no PUZZLES_DIR
		{"AUTHOR_TOKEN": "short", "PUZZLES_DIR": "/p"},        // too short
		{"AUTHOR_TOKEN": tok + " x", "PUZZLES_DIR": "/p"},     // space
		{"AUTHOR_TOKEN": tok + "\u00e9", "PUZZLES_DIR": "/p"}, // not ASCII
	} {
		if _, err := FromEnv(env(m)); err == nil {
			t.Errorf("%q: expected error", m["AUTHOR_TOKEN"])
		}
	}
}
