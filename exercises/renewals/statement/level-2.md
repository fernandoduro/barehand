# Level 2: when is the next one?

`NextRenewal(start, today)` returns the first renewal date that is later than `today`.

- On a renewal day, that day's renewal has already happened, so the answer is the one after it.
- `today` may be before the subscription starts. The answer is then its first renewal.
- `today` may also be many years after the start.

In PHP the function is `nextRenewal($start, $today)`.
