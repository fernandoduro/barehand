package transactions

import (
	"strings"
	"testing"
)

func sample() []Tx {
	return []Tx{
		{"e", "ana", "BTC", 100, 50},
		{"a", "ana", "BTC", 100, 10},
		{"c", "bob", "ETH", 300, 20},
		{"b", "ana", "ETH", 200, 20},
		{"d", "ana", "BTC", 500, 20},
	}
}

func ids(txs []Tx) string {
	s := ""
	for _, tx := range txs {
		s += tx.ID
	}
	return s
}

func TestLevel1(t *testing.T) {
	for _, tt := range []struct {
		name string
		f    Filter
		want string
	}{
		{"no filter", Filter{}, "eacbd"},
		{"user", Filter{User: "ana"}, "eabd"},
		{"user and currency", Filter{User: "ana", Currency: "BTC"}, "ead"},
		{"from and to are included", Filter{From: 10, To: 20}, "acbd"},
		{"everything", Filter{User: "ana", Currency: "BTC", From: 11, To: 50}, "ed"},
		{"nothing", Filter{User: "zoe"}, ""},
	} {
		if got := ids(Find(sample(), tt.f)); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestLevel2(t *testing.T) {
	for limit := 1; limit <= 6; limit++ {
		got, cursor, pages := "", "", 0
		for {
			page, next, err := FindPage(sample(), Filter{}, cursor, limit)
			if err != nil {
				t.Fatal(err)
			}
			got += ids(page)
			pages++
			if next == "" || pages > 9 {
				break
			}
			cursor = next
		}
		if want := (5 + limit - 1) / limit; got != "abcde" || pages != want {
			t.Errorf("limit %d: got %q in %d pages, want %q in %d", limit, got, pages, "abcde", want)
		}
	}
	if page, _, _ := FindPage(sample(), Filter{User: "ana"}, "", 2); ids(page) != "ab" {
		t.Errorf("with a filter: got %q, want %q", ids(page), "ab")
	}
	if _, _, err := FindPage(sample(), Filter{}, "???", 2); err == nil {
		t.Error("bad cursor: want an error")
	}
	if _, _, err := FindPage(sample(), Filter{}, "", 0); err == nil {
		t.Error("limit 0: want an error")
	}
	txs := sample()
	FindPage(txs, Filter{}, "", 2)
	if ids(txs) != "eacbd" {
		t.Error("FindPage changed the caller's list")
	}
}

func TestLevel3(t *testing.T) {
	txs := []Tx{
		{"d", "ana", "BTC", 100, 125},
		{"a", "ana", "BTC", 100, 0},
		{"b", "ana", "BTC", 100, 60},
		{"c", "ana", "BTC", 100, 120},
		{"e", "ana", "BTC", 100, 186},
		{"f", "bob", "BTC", 100, 1},
		{"g", "ana", "ETH", 100, 2},
		{"h", "ana", "BTC", 101, 3},
	}
	if got := strings.Join(Duplicates(txs, 60), ""); got != "bcd" {
		t.Errorf("got %q, want %q", got, "bcd")
	}
	if got := Duplicates(nil, 60); len(got) != 0 {
		t.Errorf("no transactions: got %v", got)
	}
}
