// Package iterator gives numbers one at a time, from different places.
package iterator

// LEVEL 1. Take one number from each list in turn. Skip lists that have ended.
// [1 2 3] and [4 5 6] give [1 4 2 5 3 6]. [1 2 3] and [4] give [1 4 2 3].

func Interleave(lists [][]int) []int {
	return nil
}

// LEVEL 2. An Iterator gives one number per call. Next is only called when HasNext is true.
// Calling HasNext many times must not skip anything.

type Iterator interface {
	HasNext() bool
	Next() int
}

// NewList goes through a slice.
func NewList(values []int) Iterator {
	return nil
}

// NewRange counts from start, adding step (above 0), and stops before end.
// NewRange(1, 10, 2) gives 1 3 5 7 9.
func NewRange(start, end, step int) Iterator {
	return nil
}

// LEVEL 3. The same as Level 1, but with iterators. Don't read them all into memory.

func NewInterleave(its []Iterator) Iterator {
	return nil
}

// LEVEL 4. Give only the numbers where keep returns true.

func NewFilter(it Iterator, keep func(int) bool) Iterator {
	return nil
}
