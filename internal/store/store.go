package store

import (
	"database/sql"
	"errors"
	"math"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const (
	StatusNew        = "new"
	StatusInProgress = "in progress"
	StatusSolved     = "solved"
)

const (
	dirMode = 0o755
	// A second connection to ":memory:" would open a separate, empty database.
	maxOpenConns     = 1
	bestMinutesScale = 10
)

// In the DSN because synchronous is set per connection.
const pragmas = "?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"

const schema = `
CREATE TABLE IF NOT EXISTS saved_code (
	slug TEXT NOT NULL, lang TEXT NOT NULL, code TEXT NOT NULL, updated_at INTEGER NOT NULL,
	PRIMARY KEY (slug, lang));
CREATE TABLE IF NOT EXISTS attempts (
	id INTEGER PRIMARY KEY, slug TEXT NOT NULL, lang TEXT NOT NULL,
	started_at INTEGER NOT NULL, closed_at INTEGER);
CREATE TABLE IF NOT EXISTS level_passes (
	attempt_id INTEGER NOT NULL REFERENCES attempts(id), level INTEGER NOT NULL,
	passed_at INTEGER NOT NULL, runs INTEGER NOT NULL,
	PRIMARY KEY (attempt_id, level));
CREATE TABLE IF NOT EXISTS runs (
	id INTEGER PRIMARY KEY, attempt_id INTEGER NOT NULL REFERENCES attempts(id), level INTEGER NOT NULL,
	at INTEGER NOT NULL, status TEXT NOT NULL, passed INTEGER NOT NULL, total INTEGER NOT NULL);
`

type Attempt struct {
	ID        int64     `json:"id"`
	StartedAt time.Time `json:"started_at"`
}

type LevelPass struct {
	Level    int       `json:"level"`
	PassedAt time.Time `json:"passed_at"`
	Runs     int       `json:"runs"`
}

type Summary struct {
	Status      string   `json:"status"`
	BestMinutes *float64 `json:"best_minutes"`
}

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path+pragmas)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(maxOpenConns)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) inTx(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func ms(t time.Time) int64 { return t.UnixMilli() }

func fromMS(v int64) time.Time { return time.UnixMilli(v).UTC() }

func (s *Store) SavedCode(slug, lang string) (string, bool, error) {
	var code string
	err := s.db.QueryRow(`SELECT code FROM saved_code WHERE slug = ? AND lang = ?`, slug, lang).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return code, err == nil, err
}

func (s *Store) SaveCode(slug, lang, code string, at time.Time) error {
	_, err := s.db.Exec(`INSERT INTO saved_code (slug, lang, code, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (slug, lang) DO UPDATE SET code = excluded.code, updated_at = excluded.updated_at`,
		slug, lang, code, ms(at))
	return err
}

func (s *Store) OpenAttempt(slug, lang string, now time.Time) (Attempt, error) {
	var a Attempt
	err := s.inTx(func(tx *sql.Tx) error {
		var started int64
		err := tx.QueryRow(`SELECT id, started_at FROM attempts WHERE slug = ? AND lang = ? AND closed_at IS NULL
			ORDER BY id DESC LIMIT 1`, slug, lang).Scan(&a.ID, &started)
		if errors.Is(err, sql.ErrNoRows) {
			a, err = insertAttempt(tx, slug, lang, now)
			return err
		}
		a.StartedAt = fromMS(started)
		return err
	})
	if err != nil {
		return Attempt{}, err
	}
	return a, nil
}

func (s *Store) NewAttempt(slug, lang string, now time.Time) (Attempt, error) {
	var a Attempt
	err := s.inTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE attempts SET closed_at = ? WHERE slug = ? AND lang = ? AND closed_at IS NULL`,
			ms(now), slug, lang); err != nil {
			return err
		}
		var err error
		a, err = insertAttempt(tx, slug, lang, now)
		return err
	})
	if err != nil {
		return Attempt{}, err
	}
	return a, nil
}

func insertAttempt(tx *sql.Tx, slug, lang string, now time.Time) (Attempt, error) {
	res, err := tx.Exec(`INSERT INTO attempts (slug, lang, started_at) VALUES (?, ?, ?)`, slug, lang, ms(now))
	if err != nil {
		return Attempt{}, err
	}
	id, err := res.LastInsertId()
	return Attempt{ID: id, StartedAt: fromMS(ms(now))}, err
}

func (s *Store) RecordRun(attemptID int64, level int, at time.Time, status string, passed, total int, passedLevels []int) error {
	return s.inTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO runs (attempt_id, level, at, status, passed, total) VALUES (?, ?, ?, ?, ?, ?)`,
			attemptID, level, ms(at), status, passed, total); err != nil {
			return err
		}
		var runs int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM runs WHERE attempt_id = ?`, attemptID).Scan(&runs); err != nil {
			return err
		}
		for _, lvl := range passedLevels {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO level_passes (attempt_id, level, passed_at, runs) VALUES (?, ?, ?, ?)`,
				attemptID, lvl, ms(at), runs); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) PassedLevels(attemptID int64) ([]LevelPass, error) {
	rows, err := s.db.Query(`SELECT level, passed_at, runs FROM level_passes WHERE attempt_id = ? ORDER BY level`, attemptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LevelPass{}
	for rows.Next() {
		var p LevelPass
		var at int64
		if err := rows.Scan(&p.Level, &at, &p.Runs); err != nil {
			return nil, err
		}
		p.PassedAt = fromMS(at)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Summary(slug, lang string, levels int) (Summary, error) {
	var best sql.NullInt64
	err := s.db.QueryRow(`SELECT MIN(lp.passed_at - a.started_at) FROM level_passes lp
		JOIN attempts a ON a.id = lp.attempt_id
		WHERE a.slug = ? AND a.lang = ? AND lp.level = ?`, slug, lang, levels).Scan(&best)
	if err != nil {
		return Summary{}, err
	}
	if best.Valid {
		minutes := float64(best.Int64) / float64(time.Minute.Milliseconds())
		m := math.Round(minutes*bestMinutesScale) / bestMinutesScale
		return Summary{Status: StatusSolved, BestMinutes: &m}, nil
	}
	var touched int
	err = s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM attempts WHERE slug = ? AND lang = ?)
		+ (SELECT COUNT(*) FROM saved_code WHERE slug = ? AND lang = ?)`, slug, lang, slug, lang).Scan(&touched)
	if err != nil {
		return Summary{}, err
	}
	if touched > 0 {
		return Summary{Status: StatusInProgress}, nil
	}
	return Summary{Status: StatusNew}, nil
}
