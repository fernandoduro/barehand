// Package pagination lists transactions, newest first, one page at a time.
// The code already exists, and it has bugs.
//
// LEVEL 1. A bad cursor must return ErrBadCursor. A limit of 0 or less must return an error.
// List must not change the caller's slice.
// LEVEL 2. The last page must have an empty Next.
// LEVEL 3. Several items can have the same time. Every item must appear exactly once. For the same
// time, the highest ID comes first.
// LEVEL 4. Cursors made by the old version (only a timestamp) must still work.
package pagination

import (
	"encoding/base64"
	"errors"
	"sort"
	"strconv"
	"time"
)

var ErrBadCursor = errors.New("bad cursor")

type Tx struct {
	ID        string
	CreatedAt time.Time
}

type Page struct {
	Items []Tx
	Next  string
}

func List(all []Tx, cursor string, limit int) (Page, error) {
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	before, _ := decode(cursor)
	var page Page
	for _, tx := range all {
		if cursor != "" && !tx.CreatedAt.Before(before) {
			continue
		}
		page.Items = append(page.Items, tx)
		if len(page.Items) == limit {
			page.Next = encode(tx)
			break
		}
	}
	return page, nil
}

func encode(tx Tx) string {
	return base64.URLEncoding.EncodeToString([]byte(strconv.FormatInt(tx.CreatedAt.UnixNano(), 10)))
}

func decode(cursor string) (time.Time, error) {
	raw, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, ErrBadCursor
	}
	n, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return time.Time{}, ErrBadCursor
	}
	return time.Unix(0, n), nil
}
