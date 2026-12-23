// LEVEL 4: shutting down. Look for "NEW" to find what changed.
//
// The idea: if our program is stopping, the send failed because of US, not the message. Don't
// count it as a failure. Claim gave us the message for a limited time (a lease). When that ends,
// another worker takes it.
package outbox

import (
	"context"
	"errors"
	"time"
)

// ErrPermanent marks a failure that retrying can't fix (deleted post, revoked token).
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
	Jitter      func(time.Duration) time.Duration
}

func (w *Worker) RunOnce(ctx context.Context) (bool, error) {
	msg, err := w.Store.Claim(ctx)
	if err != nil {
		return false, err
	}
	if msg == nil {
		return false, nil // nothing to do, and that's not an error
	}

	// The message ID is the idempotency key. If we send twice by accident, the provider sees
	// the same key and can ignore the second one.
	providerID, err := w.Sender.Send(ctx, msg.ID, msg.Body)
	if err == nil {
		// If MarkSent fails, we return the error. The message was sent but not recorded, so
		// it will be sent again later. This is why the key matters.
		return true, w.Store.MarkSent(ctx, msg.ID, providerID)
	}

	// NEW: this must come before the other error checks. Otherwise, stopping the program on
	// the last attempt would mark a good message as dead.
	if ctx.Err() != nil {
		return true, ctx.Err()
	}

	if errors.Is(err, ErrPermanent) {
		return true, w.Store.MarkDead(ctx, msg.ID, err.Error())
	}

	if msg.Attempts >= w.MaxAttempts {
		return true, w.Store.MarkDead(ctx, msg.ID, err.Error())
	}

	var limited RateLimited
	if errors.As(err, &limited) {
		return true, w.Store.Retry(ctx, msg.ID, limited.After, err.Error())
	}

	return true, w.Store.Retry(ctx, msg.ID, w.backoff(msg.Attempts), err.Error())
}

// Attempt 1 waits BaseDelay, attempt 2 waits double, attempt 3 double again.
func (w *Worker) backoff(attempts int) time.Duration {
	delay := w.BaseDelay
	for i := 1; i < attempts; i++ {
		delay *= 2
		if delay >= w.MaxDelay {
			delay = w.MaxDelay // never wait longer than this
			break
		}
	}
	// Jitter changes the time a little at random. Without it, all the messages that failed
	// together would retry together.
	return w.Jitter(delay)
}
