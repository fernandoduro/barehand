// Package ratelimit limits requests per key, with a token bucket.
//
// LEVEL 1. Each key may make "burst" requests. After that, Allow returns false.
// LEVEL 2. Buckets refill at perSecond tokens a second, up to burst. When refused, also return
// how long until the next token.
// LEVEL 3. Many goroutines call Allow at the same time.
package ratelimit

import "time"

type Limiter struct {
	// your fields
}

func New(perSecond float64, burst int, now func() time.Time) *Limiter { return &Limiter{} }

// Allow says if this request may pass. Use l.now(), never time.Now().
func (l *Limiter) Allow(key string) (ok bool, retryAfter time.Duration) { return false, 0 }
