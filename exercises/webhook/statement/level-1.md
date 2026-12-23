# Level 1: check the signature

`Handler(secret, now, inbox)` returns an `http.Handler` that receives events sent by `POST`, signed the way Slack signs them:

- header `X-Slack-Request-Timestamp`: Unix time in seconds, in decimal
- header `X-Slack-Signature`: `"v0=" + hex(HMAC-SHA256(secret, "v0:" + timestamp + ":" + rawBody))`, in lowercase hex

Answer `200` when the signature is right, and `401` when it is wrong or missing.
