// LEVEL 4: cursors from the old version. Look for "FIXED".
//
// The bug would be ours: our new format would refuse cursors that users already have. An old
// cursor has no id, so treat it the way the old code did.
package pagination

import (
	"encoding/base64"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ErrBadCursor = errors.New("bad cursor")
var ErrBadLimit = errors.New("limit must be positive")

type Tx struct {
	ID        string
	CreatedAt time.Time
}

type Page struct {
	Items []Tx
	Next  string
}

func List(all []Tx, cursor string, limit int) (Page, error) {
	if limit <= 0 {
		return Page{}, ErrBadLimit
	}

	var last Tx // the last item the user already saw
	if cursor != "" {
		var err error
		last, err = decode(cursor)
		if err != nil {
			return Page{}, err
		}
	}

	sorted := append([]Tx{}, all...)
	sort.Slice(sorted, func(i, j int) bool {
		return comesBefore(sorted[i], sorted[j])
	})

	var page Page
	for _, tx := range sorted {
		if cursor != "" && !comesBefore(last, tx) {
			continue
		}
		if len(page.Items) == limit {
			page.Next = encode(page.Items[limit-1])
			break
		}
		page.Items = append(page.Items, tx)
	}
	return page, nil
}

// comesBefore is the one rule for the order: newest first, then the highest id.
func comesBefore(a, b Tx) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.After(b.CreatedAt)
	}
	return a.ID > b.ID
}

func encode(tx Tx) string {
	text := strconv.FormatInt(tx.CreatedAt.UnixNano(), 10) + "|" + tx.ID
	return base64.URLEncoding.EncodeToString([]byte(text))
}

func decode(cursor string) (Tx, error) {
	raw, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return Tx{}, ErrBadCursor
	}
	// FIXED: if there's no "|", this is an old cursor: ts gets the whole text and id is "".
	// No id is lower than "", so every item with that same time is skipped, like before.
	ts, id, _ := strings.Cut(string(raw), "|")
	n, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return Tx{}, ErrBadCursor
	}
	return Tx{ID: id, CreatedAt: time.Unix(0, n)}, nil
}
