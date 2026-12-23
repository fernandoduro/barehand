package outbox

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

type fakeStore struct {
	next    *Message
	claim   error
	sentErr error
	log     string
}

func (f *fakeStore) Claim(context.Context) (*Message, error) { return f.next, f.claim }
func (f *fakeStore) MarkSent(_ context.Context, id, p string) error {
	f.log += fmt.Sprintf("sent %s %s;", id, p)
	return f.sentErr
}
func (f *fakeStore) Retry(_ context.Context, id string, in time.Duration, _ string) error {
	f.log += fmt.Sprintf("retry %s %s;", id, in)
	return nil
}
func (f *fakeStore) MarkDead(_ context.Context, id, _ string) error {
	f.log += fmt.Sprintf("dead %s;", id)
	return nil
}

type sendFunc func(key string) (string, error)

func (s sendFunc) Send(_ context.Context, key, _ string) (string, error) { return s(key) }

func worker(st Store, s sendFunc) *Worker {
	return &Worker{Store: st, Sender: s, MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: 5 * time.Second,
		Jitter: func(d time.Duration) time.Duration { return d }}
}

func run(t *testing.T, name string, attempts int, sendErr error, want string) {
	t.Helper()
	st := &fakeStore{next: &Message{ID: "m1", Attempts: attempts}}
	did, err := worker(st, func(key string) (string, error) { return "p-" + key, sendErr }).RunOnce(t.Context())
	if !did || err != nil {
		t.Errorf("%s: got %v, %v; want true, nil", name, did, err)
	}
	if st.log != want {
		t.Errorf("%s: store saw %q, want %q", name, st.log, want)
	}
}

func TestLevel1(t *testing.T) {
	run(t, "success", 1, nil, "sent m1 p-m1;")
	if did, err := worker(&fakeStore{}, nil).RunOnce(t.Context()); did || err != nil {
		t.Errorf("no messages: got %v, %v; want false, nil", did, err)
	}
	down := errors.New("db down")
	if _, err := worker(&fakeStore{claim: down}, nil).RunOnce(t.Context()); !errors.Is(err, down) {
		t.Errorf("Claim failed: got error %v", err)
	}
	st := &fakeStore{next: &Message{ID: "m1", Attempts: 1}, sentErr: down}
	if _, err := worker(st, func(string) (string, error) { return "p", nil }).RunOnce(t.Context()); !errors.Is(err, down) {
		t.Errorf("MarkSent failed: got error %v", err)
	}
}

func TestLevel2(t *testing.T) {
	boom := errors.New("boom")
	run(t, "attempt 1", 1, boom, "retry m1 1s;")
	run(t, "attempt 2", 2, boom, "retry m1 2s;")
	run(t, "attempt 3", 3, boom, "retry m1 4s;")
	run(t, "attempt 4, max delay is 5s", 4, boom, "retry m1 5s;")
	run(t, "attempt 5 of 5", 5, boom, "dead m1;")
}

func TestLevel3(t *testing.T) {
	run(t, "permanent", 1, fmt.Errorf("x: %w", ErrPermanent), "dead m1;")
	run(t, "rate limited", 1, fmt.Errorf("x: %w", RateLimited{30 * time.Second}), "retry m1 30s;")
	run(t, "rate limited on the last attempt", 5, RateLimited{time.Second}, "dead m1;")
}

func TestLevel4(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	st := &fakeStore{next: &Message{ID: "m1", Attempts: 5}}
	_, err := worker(st, func(string) (string, error) { cancel(); return "", ctx.Err() }).RunOnce(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v, want context canceled", err)
	}
	if st.log != "" {
		t.Errorf("store saw %q, want nothing", st.log)
	}
}
