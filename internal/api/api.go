package api

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/store"
)

type Server struct {
	byslug  map[string]*exercise.Exercise
	order   []*exercise.Exercise
	store   *store.Store
	runners runner.ByLanguage
	now     func() time.Time
	// The store's connection goes to a random waiter, so writes queue here to land in arrival order.
	writes sync.Mutex
}

func New(exs []*exercise.Exercise, st *store.Store, runners runner.ByLanguage, now func() time.Time) *Server {
	s := &Server{byslug: map[string]*exercise.Exercise{}, order: exs, store: st, runners: runners, now: now}
	for _, e := range exs {
		s.byslug[e.Slug] = e
	}
	return s
}

func (s *Server) Handler(static fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/exercises", s.catalog)
	mux.HandleFunc("GET /api/exercises/{slug}", s.detail)
	mux.HandleFunc("PUT /api/exercises/{slug}/code", s.saveCode)
	mux.HandleFunc("POST /api/exercises/{slug}/run", s.run)
	mux.HandleFunc("POST /api/exercises/{slug}/attempts", s.newAttempt)
	mux.Handle("/", spa(static))
	// /run executes the posted code, so no other site may reach it through the user's browser.
	return loopbackOnly(http.NewCrossOriginProtection().Handler(mux))
}

// A foreign name re-resolved to 127.0.0.1 passes as same-origin, so the Host itself must be checked.
func loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopback(r.Host) {
			fail(w, httpError{http.StatusForbidden, "host " + r.Host + " is not allowed"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopback(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = strings.TrimSuffix(strings.TrimPrefix(hostport, "["), "]")
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type httpError struct {
	code int
	msg  string
}

func (e httpError) Error() string { return e.msg }

func fail(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	var he httpError
	if errors.As(err, &he) {
		code = he.code
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (s *Server) lookup(slug, lang string) (*exercise.Exercise, error) {
	e, ok := s.byslug[slug]
	if !ok {
		return nil, httpError{http.StatusNotFound, "no exercise " + slug}
	}
	if !e.HasLanguage(lang) {
		return nil, httpError{http.StatusNotFound, slug + " has no " + lang + " version"}
	}
	return e, nil
}

type catalogRow struct {
	Slug       string                   `json:"slug"`
	Title      string                   `json:"title"`
	Source     string                   `json:"source"`
	Difficulty string                   `json:"difficulty"`
	Tags       []string                 `json:"tags"`
	Levels     int                      `json:"levels"`
	Languages  []string                 `json:"languages"`
	Progress   map[string]store.Summary `json:"progress"`
}

func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	rows := []catalogRow{}
	for _, e := range s.order {
		row := catalogRow{Slug: e.Slug, Title: e.Meta.Title, Source: e.Meta.Source, Difficulty: e.Meta.Difficulty,
			Tags: list(e.Meta.Tags), Levels: e.Meta.Levels, Languages: e.Meta.Languages, Progress: map[string]store.Summary{}}
		for _, lang := range e.Meta.Languages {
			sum, err := s.store.Summary(e.Slug, lang, e.Meta.Levels)
			if err != nil {
				fail(w, err)
				return
			}
			row.Progress[lang] = sum
		}
		rows = append(rows, row)
	}
	writeJSON(w, http.StatusOK, rows)
}

type detailView struct {
	Slug       string            `json:"slug"`
	Title      string            `json:"title"`
	Source     string            `json:"source"`
	Difficulty string            `json:"difficulty"`
	Tags       []string          `json:"tags"`
	Levels     int               `json:"levels"`
	Mode       string            `json:"mode"`
	Languages  []string          `json:"languages"`
	Lang       string            `json:"lang"`
	Code       string            `json:"code"`
	Attempt    store.Attempt     `json:"attempt"`
	Passed     []store.LevelPass `json:"passed_levels"`
	Unlocked   int               `json:"unlocked"`
	Statements []string          `json:"statements"`
	Cases      []exercise.Level  `json:"cases"`
}

func list[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func withLists(res runner.Result) runner.Result {
	res.Levels = list(res.Levels)
	for i := range res.Levels {
		res.Levels[i].Cases = list(res.Levels[i].Cases)
	}
	return res
}

func unlocked(e *exercise.Exercise, passed []store.LevelPass) int {
	n := 1
	for _, p := range passed {
		if p.Level+1 > n {
			n = p.Level + 1
		}
	}
	return min(n, e.Meta.Levels)
}

func (s *Server) view(e *exercise.Exercise, lang string, a store.Attempt) (detailView, error) {
	code, ok, err := s.store.SavedCode(e.Slug, lang)
	if err != nil {
		return detailView{}, err
	}
	if !ok {
		if code, err = e.Starter(lang); err != nil {
			return detailView{}, err
		}
	}
	passed, err := s.store.PassedLevels(a.ID)
	if err != nil {
		return detailView{}, err
	}
	n := unlocked(e, passed)
	v := detailView{Slug: e.Slug, Title: e.Meta.Title, Source: e.Meta.Source, Difficulty: e.Meta.Difficulty,
		Tags: list(e.Meta.Tags), Levels: e.Meta.Levels, Mode: e.Meta.Mode, Languages: e.Meta.Languages,
		Lang: lang, Code: code, Attempt: a, Passed: passed, Unlocked: n, Statements: e.Statements[:n], Cases: []exercise.Level{}}
	if e.Meta.Mode == exercise.ModeCases {
		v.Cases = e.Levels[:n]
	}
	return v, nil
}

func (s *Server) detail(w http.ResponseWriter, r *http.Request) {
	slug, lang := r.PathValue("slug"), r.URL.Query().Get("lang")
	if e, ok := s.byslug[slug]; ok && lang == "" {
		lang = e.Meta.Languages[0]
	}
	e, err := s.lookup(slug, lang)
	if err != nil {
		fail(w, err)
		return
	}
	a, err := s.store.OpenAttempt(e.Slug, lang, s.now())
	if err != nil {
		fail(w, err)
		return
	}
	v, err := s.view(e, lang, a)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func decode(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return httpError{http.StatusBadRequest, "bad body: " + err.Error()}
	}
	return nil
}

var errNoCode = httpError{http.StatusBadRequest, "bad body: code is required"}

func (s *Server) saveCode(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	e, err := s.lookup(r.PathValue("slug"), lang)
	if err != nil {
		fail(w, err)
		return
	}
	var body struct {
		Code *string `json:"code"`
	}
	if err := decode(r, &body); err != nil {
		fail(w, err)
		return
	}
	if body.Code == nil {
		fail(w, errNoCode)
		return
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	if err := s.store.SaveCode(e.Slug, lang, *body.Code, s.now()); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) run(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Lang  string  `json:"lang"`
		Code  *string `json:"code"`
		Level int     `json:"level"`
	}
	if err := decode(r, &body); err != nil {
		fail(w, err)
		return
	}
	if body.Code == nil {
		fail(w, errNoCode)
		return
	}
	e, err := s.lookup(r.PathValue("slug"), body.Lang)
	if err != nil {
		fail(w, err)
		return
	}
	lr, err := s.runners.For(body.Lang)
	if err != nil {
		fail(w, err)
		return
	}
	a, err := s.submit(e, body.Lang, *body.Code, body.Level)
	if err != nil {
		fail(w, err)
		return
	}
	res, err := lr.Run(r.Context(), e, *body.Code, body.Level)
	if err != nil {
		fail(w, err)
		return
	}
	ok, total := 0, 0
	for _, l := range res.Levels {
		for _, c := range l.Cases {
			total++
			if c.Passed {
				ok++
			}
		}
	}
	if err := s.store.RecordRun(a.ID, body.Level, s.now(), res.Status, ok, total, res.PassedLevels()); err != nil {
		fail(w, err)
		return
	}
	passed, err := s.store.PassedLevels(a.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": withLists(res), "passed_levels": passed, "unlocked": unlocked(e, passed)})
}

func (s *Server) submit(e *exercise.Exercise, lang, code string, level int) (store.Attempt, error) {
	s.writes.Lock()
	defer s.writes.Unlock()
	a, err := s.store.OpenAttempt(e.Slug, lang, s.now())
	if err != nil {
		return store.Attempt{}, err
	}
	passed, err := s.store.PassedLevels(a.ID)
	if err != nil {
		return store.Attempt{}, err
	}
	if level < 1 || level > unlocked(e, passed) {
		return store.Attempt{}, httpError{http.StatusBadRequest, "level is locked"}
	}
	return a, s.store.SaveCode(e.Slug, lang, code, s.now())
}

func (s *Server) newAttempt(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Lang string `json:"lang"`
	}
	if err := decode(r, &body); err != nil {
		fail(w, err)
		return
	}
	e, err := s.lookup(r.PathValue("slug"), body.Lang)
	if err != nil {
		fail(w, err)
		return
	}
	starter, err := e.Starter(body.Lang)
	if err != nil {
		fail(w, err)
		return
	}
	a, err := s.reset(e, body.Lang, starter)
	if err != nil {
		fail(w, err)
		return
	}
	v, err := s.view(e, body.Lang, a)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) reset(e *exercise.Exercise, lang, starter string) (store.Attempt, error) {
	s.writes.Lock()
	defer s.writes.Unlock()
	a, err := s.store.NewAttempt(e.Slug, lang, s.now())
	if err != nil {
		return store.Attempt{}, err
	}
	return a, s.store.SaveCode(e.Slug, lang, starter, s.now())
}

func spa(static fs.FS) http.Handler {
	if static == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "UI not built: run make build", http.StatusNotFound)
		})
	}
	if _, err := fs.Stat(static, "index.html"); err != nil {
		return spa(nil)
	}
	files := http.FileServerFS(static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name != "" {
			if _, err := fs.Stat(static, name); err == nil {
				files.ServeHTTP(w, r)
				return
			}
		}
		http.ServeFileFS(w, r, static, "index.html")
	})
}
