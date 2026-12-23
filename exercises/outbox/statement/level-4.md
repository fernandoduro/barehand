# Level 4: shutting down

If `Send` failed and `ctx` was cancelled while it was running, the failure is not the message's fault. Return the context's error (`errors.Is(err, context.Canceled)` must hold) and make no call to the store, even if this was the last attempt.
