// LEVEL 3: save the event, then answer. Look for "NEW" to find what changed.
//
// The idea: 200 means "I have it, don't send it again". So save first and answer after. If
// saving fails, answer 500, and Slack will retry.
package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"
)

const maxBody = 1 << 20 // 1 MB: don't let a stranger fill our memory

const maxAge = 5 * time.Minute

type Inbox interface {
	Save(ctx context.Context, eventID string, body []byte) (inserted bool, err error)
}

func Handler(secret string, now func() time.Time, inbox Inbox) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Read the raw bytes first. The signature covers these exact bytes, so we can't
		// decode the JSON and encode it again: spaces and order could change.
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			http.Error(w, "can't read the body", http.StatusBadRequest)
			return // without return, the function continues after the error
		}

		timestamp := r.Header.Get("X-Slack-Request-Timestamp")
		signature := r.Header.Get("X-Slack-Signature")
		if !validSignature(secret, timestamp, body, signature) {
			http.Error(w, "bad signature", http.StatusUnauthorized)
			return
		}

		if !recent(timestamp, now()) {
			http.Error(w, "too old", http.StatusUnauthorized)
			return
		}

		// NEW: only now, after trusting the sender, look inside the body.
		var event struct {
			ID string `json:"event_id"`
		}
		if err := json.Unmarshal(body, &event); err != nil || event.ID == "" {
			http.Error(w, "bad event", http.StatusBadRequest)
			return
		}

		// NEW: Save ignores an id it already has. We don't check "inserted", because a
		// duplicate is also a success: we have the event, so the answer is still 200.
		if _, err := inbox.Save(r.Context(), event.ID, body); err != nil {
			http.Error(w, "try again later", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	})
}

func validSignature(secret, timestamp string, body []byte, signature string) bool {
	// Slack signs the text "v0:timestamp:body".
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("v0:" + timestamp + ":"))
	mac.Write(body)
	want := "v0=" + hex.EncodeToString(mac.Sum(nil))

	// hmac.Equal always takes the same time. With ==, the time could tell an attacker how
	// many characters were right.
	return hmac.Equal([]byte(want), []byte(signature))
}

// The timestamp is text with the Unix time in seconds.
func recent(timestamp string, now time.Time) bool {
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	age := now.Sub(time.Unix(seconds, 0))
	// Abs, because a time far in the future is wrong too.
	return age.Abs() <= maxAge
}
