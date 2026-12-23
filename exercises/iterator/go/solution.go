package iterator

func Interleave(lists [][]int) []int {
	// The longest list tells us how many positions to visit.
	longest := 0
	for _, list := range lists {
		if len(list) > longest {
			longest = len(list)
		}
	}

	result := []int{}
	for i := 0; i < longest; i++ {
		for _, list := range lists {
			// Check the length first: reading past the end of a slice panics.
			if i < len(list) {
				result = append(result, list[i])
			}
		}
	}
	return result
}

// Any type with these two methods is an Iterator. In Go you don't write "implements".
type Iterator interface {
	HasNext() bool
	Next() int
}

type listIterator struct {
	values []int
	next   int // position of the next value to give
}

func NewList(values []int) Iterator {
	return &listIterator{values: values}
}

// The methods use a pointer (*listIterator), because Next must change the real one, not a copy.
func (l *listIterator) HasNext() bool {
	return l.next < len(l.values)
}

func (l *listIterator) Next() int {
	value := l.values[l.next]
	l.next++
	return value
}

// rangeIterator keeps no list. It only needs the next number, so a huge range costs no memory.
type rangeIterator struct {
	next, end, step int
}

func NewRange(start, end, step int) Iterator {
	return &rangeIterator{next: start, end: end, step: step}
}

func (r *rangeIterator) HasNext() bool {
	return r.next < r.end
}

func (r *rangeIterator) Next() int {
	value := r.next
	r.next += r.step
	return value
}

type interleaveIterator struct {
	queue []Iterator // only iterators that still have something
}

func NewInterleave(its []Iterator) Iterator {
	queue := []Iterator{}
	for _, it := range its {
		// Leave out the empty ones now, so every iterator in the queue is good to use.
		if it.HasNext() {
			queue = append(queue, it)
		}
	}
	return &interleaveIterator{queue: queue}
}

// Because the queue never holds a finished iterator, this is all we need.
func (m *interleaveIterator) HasNext() bool {
	return len(m.queue) > 0
}

func (m *interleaveIterator) Next() int {
	it := m.queue[0]
	m.queue = m.queue[1:] // take it from the front
	value := it.Next()
	if it.HasNext() {
		m.queue = append(m.queue, it) // back to the end of the line
	}
	return value
}

// LEVEL 4: filter.
//
// The idea: we can't know if there's a good number ahead without looking for it. So we always
// find the next good one EARLY and keep it ready.

type filterIterator struct {
	it    Iterator
	keep  func(int) bool
	value int  // the number that is ready to give
	ready bool // false means there are no more
}

func NewFilter(it Iterator, keep func(int) bool) Iterator {
	f := &filterIterator{it: it, keep: keep}
	f.advance() // prepare the first one
	return f
}

// advance looks for the next good number and keeps it.
func (f *filterIterator) advance() {
	f.ready = false
	for f.it.HasNext() {
		value := f.it.Next()
		if f.keep(value) {
			f.value = value
			f.ready = true
			return
		}
	}
}

func (f *filterIterator) HasNext() bool {
	return f.ready
}

func (f *filterIterator) Next() int {
	value := f.value // save it, because advance replaces it
	f.advance()
	return value
}
