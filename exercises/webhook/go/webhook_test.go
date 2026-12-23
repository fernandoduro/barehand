package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

const secret = "shh"

var now = time.Unix(1_800_000_000, 0)

type memInbox struct {
	seen map[string]string
	err  error
}

func (m *memInbox) Save(_ context.Context, id string, body []byte) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	if _, ok := m.seen[id]; ok {
		return false, nil
	}
	m.seen[id] = string(body)
	return true, nil
}

func send(in Inbox, body string, at time.Time, key string) int {
	ts := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("v0:" + ts + ":" + body))
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	r.Header.Set("X-Slack-Request-Timestamp", ts)
	r.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
	w := httptest.NewRecorder()
	Handler(secret, func() time.Time { return now }, in).ServeHTTP(w, r)
	return w.Code
}

func check(t *testing.T, name string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got status %d, want %d", name, got, want)
	}
}

func inbox() *memInbox { return &memInbox{seen: map[string]string{}} }

const event = `{"event_id":"Ev1","text":"hi"}`

func TestLevel1(t *testing.T) {
	check(t, "valid", send(inbox(), event, now, secret), 200)
	check(t, "wrong secret", send(inbox(), event, now, "other"), 401)
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(event))
	Handler(secret, func() time.Time { return now }, inbox()).ServeHTTP(w, r)
	check(t, "no headers", w.Code, 401)
}

func TestLevel2(t *testing.T) {
	check(t, "4 minutes old", send(inbox(), event, now.Add(-4*time.Minute), secret), 200)
	check(t, "6 minutes old", send(inbox(), event, now.Add(-6*time.Minute), secret), 401)
	check(t, "6 minutes in the future", send(inbox(), event, now.Add(6*time.Minute), secret), 401)
}

func TestLevel3(t *testing.T) {
	in := inbox()
	check(t, "new event", send(in, event, now, secret), 200)
	check(t, "same event again", send(in, event, now, secret), 200)
	if len(in.seen) != 1 || in.seen["Ev1"] != event {
		t.Errorf("inbox has %v, want only Ev1 with the raw body", in.seen)
	}
	check(t, "not JSON", send(in, "nope", now, secret), 400)
	check(t, "no event_id", send(in, "{}", now, secret), 400)
	in.err = errors.New("down")
	check(t, "inbox down", send(in, event, now, secret), 500)
	bad := inbox()
	send(bad, event, now, "other")
	if len(bad.seen) != 0 {
		t.Error("saved an event with a bad signature")
	}
}
