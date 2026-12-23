# Level 3: take turns between iterators

`NewInterleave(its)` returns an iterator that does what `Interleave` does, with iterators as the input: one number from each in turn, in the order given, skipping the ones that have no numbers left. Do not read all the numbers into memory first.

The inputs can be any `Iterator`, including one returned by `NewInterleave`. An interleave of (an interleave of `[1 2]` and `[3]`) and `[9]` gives `1 9 3 2`.

With no iterators, or only empty ones, it gives nothing. It never returns `nil`.
