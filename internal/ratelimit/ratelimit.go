// Package ratelimit is a small per-key token bucket limiter with no
// dependencies. Each key (an IP address, say) gets a bucket that holds up to
// burst tokens and refills at a steady rate; each request takes one token.
//
// Idle buckets are evicted: a bucket that has been untouched long enough to
// be completely full is indistinguishable from a brand-new one, so dropping
// it loses nothing and keeps memory bounded.
package ratelimit

import (
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter is a keyed token bucket. It is safe for concurrent use.
type Limiter struct {
	rate  float64 // tokens per second
	burst float64
	now   func() time.Time

	mu        sync.Mutex
	buckets   map[string]*bucket
	lastSweep time.Time
}

// New returns a Limiter that refills perMinute tokens per minute up to burst.
// now is the clock (time.Now in production; nil means time.Now). perMinute
// and burst below 1 are raised to 1.
func New(perMinute, burst int, now func() time.Time) *Limiter {
	if perMinute < 1 {
		perMinute = 1
	}
	if burst < 1 {
		burst = 1
	}
	if now == nil {
		now = time.Now
	}
	return &Limiter{
		rate:    float64(perMinute) / 60,
		burst:   float64(burst),
		now:     now,
		buckets: make(map[string]*bucket),
	}
}

// Allow takes a token for key. If none is available it returns false and how
// long until one is.
func (l *Limiter) Allow(key string) (ok bool, retryAfter time.Duration) {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	l.sweep(now)
	b, found := l.buckets[key]
	if !found {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens += elapsed * l.rate
		if b.tokens > l.burst {
			b.tokens = l.burst
		}
	}
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	need := (1 - b.tokens) / l.rate
	return false, time.Duration(need * float64(time.Second))
}

// Refund puts back the token the last Allow for key took, for a limit that
// only counts failures: take first, so concurrent attempts cannot slip past,
// and refund those that succeed.
func (l *Limiter) Refund(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if b, ok := l.buckets[key]; ok {
		b.tokens = min(b.tokens+1, l.burst)
	}
}

// Len returns the number of tracked keys (for tests and metrics).
func (l *Limiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

// sweep drops buckets that have been idle long enough to be full again. It
// runs at most once per full-refill period. The caller holds l.mu.
func (l *Limiter) sweep(now time.Time) {
	fill := time.Duration(l.burst / l.rate * float64(time.Second))
	if now.Sub(l.lastSweep) < fill {
		return
	}
	l.lastSweep = now
	for k, b := range l.buckets {
		if now.Sub(b.last) >= fill {
			delete(l.buckets, k)
		}
	}
}
