# Level 1: take turns

`Interleave(lists)` returns one slice built by taking one number from each list in turn: the first number of every list, in order, then the second of every list, and so on. A list that has ended, or was empty from the start, is skipped.

- `[1 2 3]` and `[4 5 6]` give `[1 4 2 5 3 6]`.
- `[1 2 3]`, `[4]`, `[]` and `[7 8]` give `[1 4 7 2 8 3]`.

With no lists, the result is empty.
