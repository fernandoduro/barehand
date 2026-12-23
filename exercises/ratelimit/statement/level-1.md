# Level 1: a budget per key

`New(perSecond, burst, now)` returns a rate limiter, and `Allow(key)` says whether a request for `key` may pass.

Each key has its own bucket of `burst` tokens and starts full. A request that passes uses one token. When the bucket is empty, `Allow` returns `false`. What one key uses does not affect another.
