package iterator

import (
	"fmt"
	"testing"
)

func all(t *testing.T, it Iterator) []int {
	t.Helper()
	if it == nil {
		t.Fatal("got a nil iterator")
	}
	out := []int{}
	for it.HasNext() && len(out) < 100 {
		it.HasNext()
		out = append(out, it.Next())
	}
	return out
}

func same(t *testing.T, name string, got []int, want ...int) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

func TestLevel1(t *testing.T) {
	same(t, "same size", Interleave([][]int{{1, 2, 3}, {4, 5, 6}}), 1, 4, 2, 5, 3, 6)
	same(t, "different sizes", Interleave([][]int{{1, 2, 3}, {4}, {}, {7, 8}}), 1, 4, 7, 2, 8, 3)
	same(t, "no lists", Interleave(nil))
}

func TestLevel2(t *testing.T) {
	same(t, "list", all(t, NewList([]int{5, 6, 7})), 5, 6, 7)
	same(t, "empty list", all(t, NewList(nil)))
	same(t, "range", all(t, NewRange(1, 10, 2)), 1, 3, 5, 7, 9)
	same(t, "range stops before end", all(t, NewRange(0, 4, 2)), 0, 2)
	same(t, "empty range", all(t, NewRange(5, 5, 1)))
}

func TestLevel3(t *testing.T) {
	same(t, "mixed", all(t, NewInterleave([]Iterator{NewList(nil), NewRange(0, 30, 10), NewList([]int{1})})), 0, 1, 10, 20)
	same(t, "nested", all(t, NewInterleave([]Iterator{
		NewInterleave([]Iterator{NewList([]int{1, 2}), NewList([]int{3})}), NewList([]int{9})})), 1, 9, 3, 2)
	same(t, "nothing", all(t, NewInterleave(nil)))
}

func TestLevel4(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	same(t, "even", all(t, NewFilter(NewRange(1, 8, 1), even)), 2, 4, 6)
	same(t, "nothing passes", all(t, NewFilter(NewList([]int{1, 3}), even)))
	same(t, "zero is a value too", all(t, NewFilter(NewList([]int{0, 1, 0}), even)), 0, 0)
}
