package pagination

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
)

func at(s int64) time.Time { return time.Unix(s, 0) }

func sample() []Tx {
	return []Tx{{"a", at(1)}, {"b", at(2)}, {"c", at(2)}, {"d", at(2)}, {"e", at(3)}}
}

func walk(t *testing.T, limit int) string {
	t.Helper()
	var ids []string
	cursor := ""
	for range 20 {
		p, err := List(sample(), cursor, limit)
		if err != nil {
			t.Fatal(err)
		}
		for _, tx := range p.Items {
			ids = append(ids, tx.ID)
		}
		if p.Next == "" {
			return strings.Join(ids, "")
		}
		cursor = p.Next
	}
	t.Fatal("pagination never ended")
	return ""
}

func TestLevel1(t *testing.T) {
	for _, c := range []string{"%%%", base64.URLEncoding.EncodeToString([]byte("hello"))} {
		if _, err := List(sample(), c, 2); !errors.Is(err, ErrBadCursor) {
			t.Errorf("cursor %q: got error %v, want ErrBadCursor", c, err)
		}
	}
	if _, err := List(sample(), "", 0); err == nil {
		t.Error("limit 0: want an error")
	}
	in := sample()
	if _, err := List(in, "", 2); err != nil {
		t.Error(err)
	}
	if in[0].ID != "a" {
		t.Error("List changed the order of the caller's slice")
	}
}

func TestLevel2(t *testing.T) {
	p, err := List(sample(), "", 5)
	if err != nil || len(p.Items) != 5 {
		t.Fatalf("got %d items, error %v; want 5", len(p.Items), err)
	}
	if p.Next != "" {
		t.Error("the last page has a Next cursor")
	}
	if p, _ := List(sample(), "", 1); p.Next == "" {
		t.Error("the first page has no Next cursor")
	}
}

func TestLevel3(t *testing.T) {
	for limit := 1; limit <= 6; limit++ {
		if got := walk(t, limit); got != "edcba" {
			t.Errorf("limit %d: all pages together give %q, want %q", limit, got, "edcba")
		}
	}
}

func TestLevel4(t *testing.T) {
	old := base64.URLEncoding.EncodeToString([]byte("2000000000"))
	p, err := List(sample(), old, 5)
	if err != nil || len(p.Items) != 1 || p.Items[0].ID != "a" {
		t.Errorf("old cursor: got %+v, error %v; want only a", p.Items, err)
	}
}
