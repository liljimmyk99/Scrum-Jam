package config

import "testing"

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := FromEnv(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Host != "" || c.Port != "8080" || c.Location.String() != "America/New_York" || c.PuzzlesDir != "" {
		t.Fatalf("got %+v", c)
	}
}

func TestOverrides(t *testing.T) {
	c, err := FromEnv(env(map[string]string{"PORT": "9000", "TZ": "Asia/Tokyo", "PUZZLES_DIR": "/srv/puzzles"}))
	if err != nil || c.Port != "9000" || c.Location.String() != "Asia/Tokyo" || c.PuzzlesDir != "/srv/puzzles" {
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

func TestInvalid(t *testing.T) {
	for _, m := range []map[string]string{{"HOST": "example.com"}, {"HOST": "127.0.0.1:8380"}, {"HOST": "[::1]"}, {"HOST": " 127.0.0.1"}, {"PORT": "abc"}, {"PORT": "0"}, {"PORT": "70000"}, {"TZ": "Nowhere/Land"}} {
		if _, err := FromEnv(env(m)); err == nil {
			t.Errorf("%v: expected error", m)
		}
	}
}
