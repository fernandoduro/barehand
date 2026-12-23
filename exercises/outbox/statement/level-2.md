# Level 2: retries

When `Send` fails, call `Store.Retry` with the delay before the next try. `Message.Attempts` counts the tries including this one. The delay is `BaseDelay` after attempt 1, twice that after attempt 2, four times after attempt 3 and so on, never more than `MaxDelay`. Pass the delay through `Jitter` and use what it returns.

When `Attempts` has reached `MaxAttempts`, call `Store.MarkDead` instead of `Retry`.

A failed send that was recorded this way is not an error of `RunOnce`: it returns `true, nil`. One message never gets more than one of `MarkSent`, `Retry` or `MarkDead`. Errors from the store are returned.
