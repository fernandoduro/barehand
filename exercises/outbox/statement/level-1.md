# Level 1: send one message

`Worker.RunOnce(ctx)` handles one queued message. It gets it from `Store.Claim`, sends it with `Sender.Send`, using the message `ID` as the idempotency key, and records it with `Store.MarkSent`, giving the message ID and the provider ID that `Send` returned. It returns `true, nil`.

- When `Claim` returns no message (`nil`), return `false, nil` and do not send anything.
- When `Claim` or `MarkSent` returns an error, return that error (`errors.Is` must find it).
