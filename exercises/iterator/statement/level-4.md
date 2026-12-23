# Level 4: filter

`NewFilter(it, keep)` returns an iterator over the numbers of `it` for which `keep` returns true, in the same order. Zero and repeated values are numbers like any other.

The rules of `Iterator` still hold, and it never returns `nil`, also when no number passes.
