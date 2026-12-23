# Level 3: store the event

The body is JSON with an `event_id` string. After the checks of the earlier levels, store the event with `inbox.Save(ctx, eventID, body)`, where `body` is the raw request body, byte for byte.

- `200` for a stored event. A repeated event also gets `200`: `Save` then returns `inserted == false` with no error, and only the first copy is kept.
- `400` when the body is not JSON or has no `event_id`.
- `500` when `Save` returns an error.

A request with a bad signature must not reach the inbox.
