// Package transactions searches a list of transactions.
package transactions

type Tx struct {
	ID       string
	User     string
	Currency string
	Amount   int // cents
	Time     int // seconds
}

// LEVEL 1. Return the transactions that match every filter that is set, in the same order.
// An empty text or a 0 means "don't filter by this". From and To are included.

type Filter struct {
	User     string
	Currency string
	From, To int
}

func Find(txs []Tx, f Filter) []Tx {
	return nil
}

// LEVEL 2. The same search, in pages. Oldest first; with the same time, the lowest ID first.
// next is the cursor for the next page, and "" on the last one. An empty cursor is the first page.
// You choose what the cursor looks like. Return an error for a bad cursor or a limit below 1.

func FindPage(txs []Tx, f Filter, cursor string, limit int) (page []Tx, next string, err error) {
	return nil, "", nil
}

// LEVEL 3. A duplicate has the same user, currency and amount as an earlier transaction, at most
// window seconds after the most recent one like it. Return the IDs of the duplicates, oldest first.

func Duplicates(txs []Tx, window int) []string {
	return nil
}
