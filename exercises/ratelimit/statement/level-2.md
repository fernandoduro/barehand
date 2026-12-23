# Level 2: refill

A bucket refills continuously at `perSecond` tokens a second and never holds more than `burst`, however long it was idle. A request passes when the bucket holds at least one whole token. A refused request uses nothing.

When `Allow` refuses, the second result is how long until the bucket holds a whole token. With `perSecond` 2 and an empty bucket it is exactly `500 * time.Millisecond`, and a request made that much later passes.

Read the time only through the `now` function given to `New`, never `time.Now()`.
