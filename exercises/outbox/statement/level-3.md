# Level 3: kinds of failure

The error from `Send` may be one of these, possibly wrapped inside another error:

- `ErrPermanent`: call `MarkDead` at once, whatever the number of attempts.
- `RateLimited`: call `Retry` with its `After` time as it is, even when that is longer than `MaxDelay`. If the attempts are used up, call `MarkDead` instead.

Other errors behave as in level 2.
