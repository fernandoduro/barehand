package transactions

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Tx struct {
	ID       string
	User     string
	Currency string
	Amount   int // cents
	Time     int // seconds
}

type Filter struct {
	User     string
	Currency string
	From, To int
}

// matches reads like the rules. A new filter means one new "if", and nothing else changes.
func (f Filter) matches(tx Tx) bool {
	if f.User != "" && tx.User != f.User {
		return false
	}
	if f.Currency != "" && tx.Currency != f.Currency {
		return false
	}
	if f.From != 0 && tx.Time < f.From {
		return false
	}
	if f.To != 0 && tx.Time > f.To {
		return false
	}
	return true
}

// Find looks at every transaction once, so it is O(n). With many searches by user, keep a map
// from user to transactions.
func Find(txs []Tx, f Filter) []Tx {
	found := []Tx{}
	for _, tx := range txs {
		if f.matches(tx) {
			found = append(found, tx)
		}
	}
	return found
}

var ErrBadCursor = errors.New("bad cursor")
var ErrBadLimit = errors.New("limit must be at least 1")

func FindPage(txs []Tx, f Filter, cursor string, limit int) ([]Tx, string, error) {
	// Check the input first.
	if limit < 1 {
		return nil, "", ErrBadLimit
	}
	var last Tx // the last item the user saw
	if cursor != "" {
		var err error
		last, err = decode(cursor)
		if err != nil {
			return nil, "", err
		}
	}

	// Find returns a new slice, so sorting it doesn't change the caller's list.
	found := Find(txs, f)
	sort.Slice(found, func(i, j int) bool {
		return comesBefore(found[i], found[j])
	})

	page := []Tx{}
	for _, tx := range found {
		// Skip everything up to and including the last item seen.
		if cursor != "" && !comesBefore(last, tx) {
			continue
		}
		// The page is full and there's one more item, so a next page exists.
		if len(page) == limit {
			return page, encode(page[limit-1]), nil
		}
		page = append(page, tx)
	}
	return page, "", nil // the loop ended, so this was the last page
}

// comesBefore is the one rule for the order. Sorting and the cursor must use the same rule.
func comesBefore(a, b Tx) bool {
	if a.Time != b.Time {
		return a.Time < b.Time
	}
	return a.ID < b.ID
}

func encode(tx Tx) string {
	return fmt.Sprintf("%d|%s", tx.Time, tx.ID)
}

func decode(cursor string) (Tx, error) {
	// Cut splits at the first "|". found is false when there isn't one.
	timeText, id, found := strings.Cut(cursor, "|")
	if !found {
		return Tx{}, ErrBadCursor
	}
	time, err := strconv.Atoi(timeText)
	if err != nil {
		return Tx{}, ErrBadCursor
	}
	return Tx{Time: time, ID: id}, nil
}

// LEVEL 3: duplicates.
//
// The idea: don't compare every pair, that's O(n²). Go from oldest to newest and remember when
// we last saw each kind of transaction. Then each one needs a single look in a map.

// kind is what makes two transactions "the same". A struct can be a map key when all its fields
// can be compared with ==. This is safer than joining texts: "a"+"bc" and "ab"+"c" are equal.
type kind struct {
	user, currency string
	amount         int
}

func Duplicates(txs []Tx, window int) []string {
	// Sort a copy, so the caller's list doesn't change.
	sorted := append([]Tx{}, txs...)
	sort.Slice(sorted, func(i, j int) bool {
		return comesBefore(sorted[i], sorted[j])
	})

	lastSeen := map[kind]int{} // kind -> time of the most recent one
	ids := []string{}
	for _, tx := range sorted {
		k := kind{user: tx.User, currency: tx.Currency, amount: tx.Amount}
		// ok matters: without it, a kind we never saw would look like time 0.
		before, ok := lastSeen[k]
		if ok && tx.Time-before <= window {
			ids = append(ids, tx.ID)
		}
		// Always update, also for duplicates: we compare with the most recent one.
		lastSeen[k] = tx.Time
	}
	return ids
}
