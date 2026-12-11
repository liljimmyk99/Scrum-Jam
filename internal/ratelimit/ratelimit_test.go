package ratelimit

import (
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func TestBurstThenBlock(t *testing.T) {
	c := &clock{time.Unix(1000, 0)}
	l := New(30, 3, c.now) // one token every 2 s
	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("request %d should pass", i)
		}
	}
	ok, retry := l.Allow("a")
	if ok || retry != 2*time.Second {
		t.Fatalf("ok=%v retry=%v, want blocked with 2s", ok, retry)
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("other keys are independent")
	}
}

func TestRefill(t *testing.T) {
	c := &clock{time.Unix(1000, 0)}
	l := New(30, 2, c.now)
	l.Allow("a")
	l.Allow("a")
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("should be empty")
	}
	c.t = c.t.Add(2 * time.Second)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("one token should have refilled")
	}
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("only one token should have refilled")
	}
	c.t = c.t.Add(time.Hour)
	l.Allow("a")
	l.Allow("a")
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("refill must cap at burst")
	}
}

func TestEvictsIdle(t *testing.T) {
	c := &clock{time.Unix(1000, 0)}
	l := New(30, 4, c.now) // full after 8 s
	for _, k := range []string{"a", "b", "c"} {
		l.Allow(k)
	}
	if l.Len() != 3 {
		t.Fatalf("len %d", l.Len())
	}
	c.t = c.t.Add(time.Minute)
	l.Allow("d")
	if l.Len() != 1 {
		t.Fatalf("idle keys should be evicted, len %d", l.Len())
	}
}
