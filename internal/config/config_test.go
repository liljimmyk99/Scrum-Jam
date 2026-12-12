package config

import "testing"

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := FromEnv(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.Location.String() != "America/New_York" {
		t.Fatalf("got %+v", c)
	}
}

func TestOverrides(t *testing.T) {
	c, err := FromEnv(env(map[string]string{"PORT": "9000", "TZ": "Asia/Tokyo"}))
	if err != nil || c.Port != "9000" || c.Location.String() != "Asia/Tokyo" {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestInvalid(t *testing.T) {
	for _, m := range []map[string]string{{"PORT": "abc"}, {"PORT": "0"}, {"PORT": "70000"}, {"TZ": "Nowhere/Land"}} {
		if _, err := FromEnv(env(m)); err == nil {
			t.Errorf("%v: expected error", m)
		}
	}
}
