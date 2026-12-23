// Package webhook receives signed events, like Slack's.
package webhook

import (
	"context"
	"net/http"
	"time"
)

// Inbox stores an event durably. inserted is false when the ID was already stored.
type Inbox interface {
	Save(ctx context.Context, eventID string, body []byte) (inserted bool, err error)
}

// LEVEL 1. Check the signature. Answer 401 when it's wrong or missing, and 200 when it's right.
//
//	header X-Slack-Request-Timestamp = Unix time in seconds
//	header X-Slack-Signature         = "v0=" + hex(HMAC-SHA256(secret, "v0:"+timestamp+":"+rawBody))
//
// LEVEL 2. Answer 401 when the timestamp is more than 5 minutes from now(), past or future.
//
// LEVEL 3. The body is JSON with an "event_id". Save the raw body in the inbox.
// 400 for bad JSON or no event_id, 500 when Save fails, 200 for new AND repeated events.
func Handler(secret string, now func() time.Time, inbox Inbox) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not implemented", http.StatusNotImplemented)
	})
}
