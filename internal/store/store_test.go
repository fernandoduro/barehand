package store

import (
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { check(t, s.Close()) })
	return s
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func openAttempt(t *testing.T, s *Store, slug, lang string, now time.Time) Attempt {
	t.Helper()
	a, err := s.OpenAttempt(slug, lang, now)
	check(t, err)
	return a
}

func newAttempt(t *testing.T, s *Store, slug, lang string, now time.Time) Attempt {
	t.Helper()
	a, err := s.NewAttempt(slug, lang, now)
	check(t, err)
	return a
}

func passedLevels(t *testing.T, s *Store, id int64) []LevelPass {
	t.Helper()
	p, err := s.PassedLevels(id)
	check(t, err)
	return p
}

func summary(t *testing.T, s *Store, slug, lang string, levels int) Summary {
	t.Helper()
	sum, err := s.Summary(slug, lang, levels)
	check(t, err)
	return sum
}

func count(t *testing.T, s *Store, query string, args ...any) int {
	t.Helper()
	var n int
	check(t, s.db.QueryRow(query, args...).Scan(&n))
	return n
}

func failInserts(t *testing.T, s *Store, table string) {
	t.Helper()
	_, err := s.db.Exec(`CREATE TRIGGER fail_insert BEFORE INSERT ON ` + table + ` BEGIN SELECT RAISE(ABORT, 'boom'); END`)
	check(t, err)
}

func TestOpenFileCreatesParentsAndPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "barehand.db")
	s, err := Open(path)
	check(t, err)
	check(t, s.SaveCode("kv", "go", "v1", t0))
	a := openAttempt(t, s, "kv", "go", t0)
	check(t, s.Close())

	s, err = Open(path)
	check(t, err)
	defer func() { check(t, s.Close()) }()
	code, ok, err := s.SavedCode("kv", "go")
	check(t, err)
	if !ok || code != "v1" {
		t.Errorf("code after reopen = %q %v", code, ok)
	}
	if got := openAttempt(t, s, "kv", "go", t0.Add(time.Hour)); got != a {
		t.Errorf("attempt after reopen = %+v, want %+v", got, a)
	}
}

func TestFileDatabaseUsesWALOnEveryConnection(t *testing.T) {
	const synchronousNormal = 1
	s, err := Open(filepath.Join(t.TempDir(), "barehand.db"))
	check(t, err)
	defer func() { check(t, s.Close()) }()
	s.db.SetMaxOpenConns(2)
	for _, name := range []string{"first", "second"} {
		conn, err := s.db.Conn(t.Context())
		check(t, err)
		defer func() { check(t, conn.Close()) }()
		var mode string
		var synchronous int
		check(t, conn.QueryRowContext(t.Context(), `PRAGMA journal_mode`).Scan(&mode))
		check(t, conn.QueryRowContext(t.Context(), `PRAGMA synchronous`).Scan(&synchronous))
		if mode != "wal" || synchronous != synchronousNormal {
			t.Errorf("%s connection: journal_mode %s, synchronous %d", name, mode, synchronous)
		}
	}
}

func TestSavedCode(t *testing.T) {
	s := open(t)
	if _, ok, err := s.SavedCode("kv", "go"); ok || err != nil {
		t.Fatalf("empty store returned code: %v %v", ok, err)
	}
	check(t, s.SaveCode("kv", "go", "v1", t0))
	check(t, s.SaveCode("kv", "go", "v2", t0.Add(time.Minute)))
	check(t, s.SaveCode("kv", "py", "py", t0))
	check(t, s.SaveCode("bank", "go", "bank", t0))
	code, ok, err := s.SavedCode("kv", "go")
	check(t, err)
	if !ok || code != "v2" {
		t.Errorf("code = %q %v", code, ok)
	}
}

func TestAttemptLifecycle(t *testing.T) {
	s := open(t)
	a := openAttempt(t, s, "kv", "go", t0)
	if again := openAttempt(t, s, "kv", "go", t0.Add(time.Hour)); again != a || !again.StartedAt.Equal(t0) {
		t.Errorf("OpenAttempt made a second attempt: %+v vs %+v", again, a)
	}
	py := openAttempt(t, s, "kv", "py", t0)
	bank := openAttempt(t, s, "bank", "go", t0)
	if py.ID == a.ID || bank.ID == a.ID {
		t.Error("attempts are shared across slug or lang")
	}
	closedAt := t0.Add(2 * time.Hour)
	fresh := newAttempt(t, s, "kv", "go", closedAt)
	if fresh.ID == a.ID || !fresh.StartedAt.Equal(closedAt) {
		t.Errorf("NewAttempt = %+v, old = %+v", fresh, a)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM attempts WHERE id = ? AND closed_at = ?`, a.ID, closedAt.UnixMilli()); n != 1 {
		t.Error("the old attempt was not closed")
	}
	if n := count(t, s, `SELECT COUNT(*) FROM attempts WHERE id IN (?, ?) AND closed_at IS NULL`, py.ID, bank.ID); n != 2 {
		t.Error("NewAttempt closed an attempt of another slug or lang")
	}
	if cur := openAttempt(t, s, "kv", "go", t0.Add(3*time.Hour)); cur != fresh {
		t.Errorf("open attempt = %+v, want %+v", cur, fresh)
	}
}

func TestOpenAttemptConcurrent(t *testing.T) {
	s := open(t)
	const callers = 50
	var wg sync.WaitGroup
	start := make(chan struct{})
	ids := make([]int64, callers)
	errs := make([]error, callers)
	for i := range callers {
		wg.Go(func() {
			<-start
			a, err := s.OpenAttempt("kv", "go", t0)
			ids[i], errs[i] = a.ID, err
		})
	}
	close(start)
	wg.Wait()
	for i := range callers {
		check(t, errs[i])
		if ids[i] != ids[0] {
			t.Fatalf("concurrent OpenAttempt returned attempts %d and %d", ids[0], ids[i])
		}
	}
}

func TestNewAttemptKeepsOldOpenWhenInsertFails(t *testing.T) {
	s := open(t)
	a := openAttempt(t, s, "kv", "go", t0)
	failInserts(t, s, "attempts")
	if _, err := s.NewAttempt("kv", "go", t0.Add(time.Hour)); err == nil {
		t.Fatal("NewAttempt succeeded")
	}
	if n := count(t, s, `SELECT COUNT(*) FROM attempts WHERE id = ? AND closed_at IS NULL`, a.ID); n != 1 {
		t.Error("the old attempt was closed without a replacement")
	}
}

func TestRecordRunKeepsFirstPass(t *testing.T) {
	s := open(t)
	a := openAttempt(t, s, "kv", "go", t0)
	if p := passedLevels(t, s, a.ID); p == nil || len(p) != 0 {
		t.Errorf("no passes = %#v, want an empty non-nil slice", p)
	}
	other := openAttempt(t, s, "bank", "go", t0)
	check(t, s.RecordRun(other.ID, 1, t0, "failed", 0, 3, nil))
	check(t, s.RecordRun(a.ID, 1, t0.Add(1*time.Minute), "failed", 0, 3, nil))
	check(t, s.RecordRun(a.ID, 1, t0.Add(5*time.Minute), "passed", 3, 3, []int{1}))
	check(t, s.RecordRun(a.ID, 2, t0.Add(9*time.Minute), "failed", 3, 5, []int{1}))
	want := []LevelPass{{Level: 1, PassedAt: t0.Add(5 * time.Minute), Runs: 2}}
	if p := passedLevels(t, s, a.ID); !reflect.DeepEqual(p, want) {
		t.Errorf("passes = %+v", p)
	}
	check(t, s.RecordRun(a.ID, 2, t0.Add(11*time.Minute), "passed", 5, 5, []int{2, 1}))
	want = append(want, LevelPass{Level: 2, PassedAt: t0.Add(11 * time.Minute), Runs: 4})
	if p := passedLevels(t, s, a.ID); !reflect.DeepEqual(p, want) {
		t.Errorf("passes = %+v", p)
	}
	if p := passedLevels(t, s, other.ID); len(p) != 0 {
		t.Errorf("other attempt passes = %+v", p)
	}
	n := count(t, s, `SELECT COUNT(*) FROM runs WHERE attempt_id = ? AND level = 2 AND at = ?
		AND status = 'failed' AND passed = 3 AND total = 5`, a.ID, t0.Add(9*time.Minute).UnixMilli())
	if n != 1 {
		t.Error("the failed run was not recorded as given")
	}
}

func TestRecordRunIsAtomic(t *testing.T) {
	s := open(t)
	a := openAttempt(t, s, "kv", "go", t0)
	failInserts(t, s, "level_passes")
	if err := s.RecordRun(a.ID, 1, t0, "passed", 3, 3, []int{1}); err == nil {
		t.Fatal("RecordRun succeeded")
	}
	if n := count(t, s, `SELECT COUNT(*) FROM runs`); n != 0 {
		t.Errorf("runs = %d, want 0", n)
	}
}

func TestSummary(t *testing.T) {
	s := open(t)
	if sum := summary(t, s, "kv", "go", 2); sum.Status != StatusNew || sum.BestMinutes != nil {
		t.Errorf("untouched = %+v", sum)
	}
	pass := func(slug, lang string, start, took time.Duration, levels ...int) {
		t.Helper()
		a := newAttempt(t, s, slug, lang, t0.Add(start))
		check(t, s.RecordRun(a.ID, len(levels), t0.Add(start+took), "passed", 5, 5, levels))
	}
	pass("kv", "go", 0, 30*time.Minute, 1, 2)
	pass("kv", "go", time.Hour, 12*time.Minute+20*time.Second, 1, 2)
	pass("kv", "go", 2*time.Hour, time.Minute, 1)
	pass("kv", "py", 0, 2*time.Minute, 1, 2)
	pass("lru", "go", 0, 3*time.Minute, 1, 2)
	sum := summary(t, s, "kv", "go", 2)
	if sum.Status != StatusSolved || sum.BestMinutes == nil || *sum.BestMinutes != 12.3 {
		t.Errorf("summary = %+v", sum)
	}

	openAttempt(t, s, "bank", "go", t0)
	if sum := summary(t, s, "bank", "go", 4); sum.Status != StatusInProgress || sum.BestMinutes != nil {
		t.Errorf("attempt only = %+v", sum)
	}
	check(t, s.SaveCode("outbox", "go", "v1", t0))
	if sum := summary(t, s, "outbox", "go", 4); sum.Status != StatusInProgress {
		t.Errorf("saved code only = %+v", sum)
	}
	for _, k := range [][2]string{{"bank", "py"}, {"outbox", "py"}, {"other", "go"}} {
		if sum := summary(t, s, k[0], k[1], 4); sum.Status != StatusNew {
			t.Errorf("%v = %+v", k, sum)
		}
	}
}
