# Level 2: iterators

An `Iterator` gives one number per call. `HasNext` says whether there is another number, and `Next` returns it and moves on. `Next` is only called when `HasNext` is true. `HasNext` may be called any number of times in a row, and that must not skip or use up anything.

- `NewList(values)` gives the numbers of the slice, in order.
- `NewRange(start, end, step)` gives `start`, `start+step`, `start+2*step` and so on, stopping before `end`. `step` is above 0. `NewRange(1, 10, 2)` gives `1 3 5 7 9`, `NewRange(0, 4, 2)` gives `0 2`, and `NewRange(5, 5, 1)` gives nothing.

Both always return a usable iterator, never `nil`, also when there is nothing to give (an empty or `nil` slice, an empty range).
