package ratelimit

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLevel1(t *testing.T) {
	l := New(2, 3, func() time.Time { return time.Unix(0, 0) })
	for i := 1; i <= 3; i++ {
		if ok, _ := l.Allow("x"); !ok {
			t.Fatalf("request %d of 3 was refused", i)
		}
	}
	if ok, _ := l.Allow("x"); ok {
		t.Error("request 4 was allowed, but the bucket holds 3")
	}
	if ok, _ := l.Allow("y"); !ok {
		t.Error("y was refused because of x")
	}
}

func TestLevel2(t *testing.T) {
	now := time.Unix(0, 0)
	l := New(2, 3, func() time.Time { return now })
	for range 3 {
		l.Allow("x")
	}
	if ok, wait := l.Allow("x"); ok || wait != 500*time.Millisecond {
		t.Errorf("empty bucket: got %v, wait %v; want false, wait 500ms", ok, wait)
	}
	now = now.Add(500 * time.Millisecond)
	if ok, _ := l.Allow("x"); !ok {
		t.Error("refused after waiting 500ms")
	}
	now = now.Add(time.Hour)
	for range 3 {
		l.Allow("x")
	}
	if ok, _ := l.Allow("x"); ok {
		t.Error("after an hour the bucket held more than 3")
	}
}

func TestLevel3(t *testing.T) {
	// One lucky round proves nothing, so the race gets many chances to show.
	for range 50 {
		l := New(1, 50, func() time.Time { return time.Unix(0, 0) })
		start := make(chan struct{})
		var allowed atomic.Int64
		var wg sync.WaitGroup
		for range 200 {
			wg.Go(func() {
				<-start
				if ok, _ := l.Allow("x"); ok {
					allowed.Add(1)
				}
			})
		}
		close(start)
		wg.Wait()
		if allowed.Load() != 50 {
			t.Fatalf("allowed %d of 200 goroutines, want 50", allowed.Load())
		}
	}
}
