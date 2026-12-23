// LEVEL 3: many goroutines at once. Look for "NEW" to find what changed.
//
// The idea: "check the tokens, then take one" must happen as one step. Without a lock, two
// goroutines can both see the last token and both take it.
package ratelimit

import (
	"sync"
	"time"
)

type bucket struct {
	tokens float64 // float, because half a token is possible while it fills
	// When we last updated tokens.
	last time.Time
}

type Limiter struct {
	// NEW: protects the map and every bucket in it. Its zero value is ready to use.
	mu        sync.Mutex
	buckets   map[string]*bucket // pointers, so a change stays saved
	burst     float64            // the size of a full bucket
	perSecond float64
	now       func() time.Time // passed in, so tests control the time without sleeping
}

func New(perSecond float64, burst int, now func() time.Time) *Limiter {
	return &Limiter{
		buckets:   map[string]*bucket{},
		burst:     float64(burst),
		perSecond: perSecond,
		now:       now,
	}
}

func (l *Limiter) Allow(key string) (bool, time.Duration) {
	// NEW: lock for the whole function. defer unlocks on every return.
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	b := l.buckets[key]
	if b == nil {
		// A new key starts with a full bucket.
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}

	// Add what was earned, but never more than a full bucket.
	passed := now.Sub(b.last).Seconds()
	b.tokens = min(l.burst, b.tokens+passed*l.perSecond)
	b.last = now

	if b.tokens < 1 {
		// How long until one whole token? Missing tokens divided by the speed.
		missing := 1 - b.tokens
		seconds := missing / l.perSecond
		return false, time.Duration(seconds * float64(time.Second))
	}
	b.tokens--
	return true, 0
}

// In production, also remove buckets nobody has used for a while. This map only grows.
