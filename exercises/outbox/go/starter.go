// Package outbox sends queued messages, with retries.
package outbox

import (
	"context"
	"errors"
	"time"
)

// ErrPermanent marks a failure that retrying cannot fix (deleted post, revoked token).
var ErrPermanent = errors.New("permanent failure")

// RateLimited says when the provider will accept requests again.
type RateLimited struct{ After time.Duration }

func (r RateLimited) Error() string { return "rate limited" }

type Message struct {
	ID       string // also the idempotency key
	Body     string
	Attempts int // including the current one; Claim increments it
}

type Store interface {
	// Claim leases the next due message, or returns nil when there is none.
	Claim(ctx context.Context) (*Message, error)
	MarkSent(ctx context.Context, id, providerID string) error
	Retry(ctx context.Context, id string, in time.Duration, reason string) error
	MarkDead(ctx context.Context, id, reason string) error
}

type Sender interface {
	Send(ctx context.Context, idempotencyKey, body string) (providerID string, err error)
}

type Worker struct {
	Store       Store
	Sender      Sender
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	Jitter      func(time.Duration) time.Duration // injected so tests are exact
}

// RunOnce handles one message. It returns true when there was a message.
//
// LEVEL 1. Claim a message, Send it with its ID as the idempotency key, then MarkSent.
// No message: return false, nil. Return errors from the store.
//
// LEVEL 2. When Send fails, Retry after BaseDelay, then 2x, 4x... up to MaxDelay. Pass the delay
// through Jitter. When Attempts reaches MaxAttempts, MarkDead instead.
//
// LEVEL 3. ErrPermanent: MarkDead at once. RateLimited: Retry after its After time, unless the
// attempts are used up.
//
// LEVEL 4. If ctx was cancelled during Send, return ctx.Err() and don't touch the store.
func (w *Worker) RunOnce(ctx context.Context) (bool, error) {
	return false, errors.New("not implemented")
}
