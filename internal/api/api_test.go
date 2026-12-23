package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/store"
)

type fakeRunner struct {
	result runner.Result
	err    error
	levels []int
	codes  []string
}

func (f *fakeRunner) Run(ctx context.Context, _ *exercise.Exercise, code string, level int) (runner.Result, error) {
	f.levels = append(f.levels, level)
	f.codes = append(f.codes, code)
	if err := ctx.Err(); err != nil {
		return runner.Result{}, err
	}
	return f.result, f.err
}

var start = time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)

type env struct {
	url     string
	handler http.Handler
	runner  *fakeRunner
	now     *time.Time
	exs     []*exercise.Exercise
}

func setupWith(t *testing.T, dbPath string, r runner.Runner, now func() time.Time) env {
	t.Helper()
	exs, err := exercise.LoadAll("../runner/golang/testdata")
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Error(err)
		}
	})
	h := New(exs, st, runner.ByLanguage{"go": r}, now).Handler(nil)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return env{url: srv.URL, handler: h, exs: exs}
}

func setupDB(t *testing.T, dbPath string) env {
	t.Helper()
	now := start
	fr := &fakeRunner{}
	e := setupWith(t, dbPath, fr, func() time.Time { return now })
	e.runner, e.now = fr, &now
	return e
}

func setup(t *testing.T) (env, *fakeRunner, *time.Time) {
	t.Helper()
	e := setupDB(t, ":memory:")
	return e, e.runner, e.now
}

func send(t *testing.T, method, url string, body io.Reader, header map[string]string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, b
}

func encode(t *testing.T, v any) io.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(b)
}

func call(t *testing.T, method, url string, body any, out any) int {
	t.Helper()
	var r io.Reader
	if body != nil {
		r = encode(t, body)
	}
	code, b := send(t, method, url, r, nil)
	if out != nil {
		if err := json.Unmarshal(b, out); err != nil {
			t.Fatalf("%s %s: %v in %q", method, url, err, b)
		}
	}
	return code
}

type detail struct {
	Code       string            `json:"code"`
	Unlocked   int               `json:"unlocked"`
	Statements []string          `json:"statements"`
	Cases      []exercise.Level  `json:"cases"`
	Passed     []store.LevelPass `json:"passed_levels"`
	Attempt    store.Attempt     `json:"attempt"`
}

type runOut struct {
	Result   runner.Result     `json:"result"`
	Passed   []store.LevelPass `json:"passed_levels"`
	Unlocked int               `json:"unlocked"`
}

type row struct {
	Slug     string                   `json:"slug"`
	Progress map[string]store.Summary `json:"progress"`
}

func passing(levels ...int) runner.Result {
	res := runner.Result{Status: runner.StatusPassed}
	for _, l := range levels {
		res.Levels = append(res.Levels, runner.LevelResult{Level: l, Passed: true})
	}
	return res
}

func runBody(code string, level int) map[string]any {
	return map[string]any{"lang": "go", "code": code, "level": level}
}

func getDetail(t *testing.T, url, slug string) detail {
	t.Helper()
	var d detail
	if code := call(t, "GET", url+"/api/exercises/"+slug+"?lang=go", nil, &d); code != 200 {
		t.Fatalf("status %d", code)
	}
	return d
}

func TestCatalog(t *testing.T) {
	srv, _, _ := setup(t)
	var rows []row
	if code := call(t, "GET", srv.url+"/api/exercises", nil, &rows); code != 200 {
		t.Fatalf("status %d", code)
	}
	if len(rows) != 3 || rows[0].Slug != "adder" || rows[0].Progress["go"].Status != store.StatusNew {
		t.Errorf("rows = %+v", rows)
	}
}

func TestCatalogShowsSolvedAfterAllLevels(t *testing.T) {
	srv, fr, now := setup(t)
	progress := func() store.Summary {
		var rows []row
		call(t, "GET", srv.url+"/api/exercises", nil, &rows)
		return rows[0].Progress["go"]
	}
	fr.result = passing(1)
	call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("x", 1), nil)
	if got := progress(); got.Status != store.StatusInProgress || got.BestMinutes != nil {
		t.Errorf("after level 1: %+v", got)
	}
	*now = now.Add(4 * time.Minute)
	fr.result = passing(1, 2)
	call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("x", 2), nil)
	got := progress()
	if got.Status != store.StatusSolved || got.BestMinutes == nil || *got.BestMinutes != 4 {
		t.Errorf("progress = %+v", got)
	}
}

func keys(t *testing.T, v any) string {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("not an object: %#v", v)
	}
	return strings.Join(slices.Sorted(maps.Keys(m)), " ")
}

func TestJSONShapes(t *testing.T) {
	srv, fr, _ := setup(t)
	fr.result = passing(1)
	const detailKeys = "attempt cases code difficulty lang languages levels mode passed_levels slug source statements tags title unlocked"
	var rows []any
	call(t, "GET", srv.url+"/api/exercises", nil, &rows)
	if got, want := keys(t, rows[0]), "difficulty languages levels progress slug source tags title"; got != want {
		t.Errorf("catalog keys %q", got)
	}
	progress := rows[0].(map[string]any)["progress"].(map[string]any)
	if got := keys(t, progress["go"]); got != "best_minutes status" {
		t.Errorf("progress keys %q", got)
	}
	var out map[string]any
	call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("x", 1), &out)
	if got := keys(t, out); got != "passed_levels result unlocked" {
		t.Errorf("run keys %q", got)
	}
	var d map[string]any
	call(t, "GET", srv.url+"/api/exercises/adder?lang=go", nil, &d)
	if got := keys(t, d); got != detailKeys {
		t.Errorf("detail keys %q", got)
	}
	if got := keys(t, d["attempt"]); got != "id started_at" {
		t.Errorf("attempt keys %q", got)
	}
	if got := keys(t, d["passed_levels"].([]any)[0]); got != "level passed_at runs" {
		t.Errorf("passed level keys %q", got)
	}
	var fresh map[string]any
	call(t, "POST", srv.url+"/api/exercises/adder/attempts", map[string]any{"lang": "go"}, &fresh)
	if got := keys(t, fresh); got != detailKeys {
		t.Errorf("new attempt keys %q", got)
	}
}

func TestListsAreNeverNull(t *testing.T) {
	srv, fr, _ := setup(t)
	for _, e := range srv.exs {
		e.Meta.Tags = nil
	}
	check := func(what, method, path string, body any, wants ...string) {
		t.Helper()
		var r io.Reader
		if body != nil {
			r = encode(t, body)
		}
		_, b := send(t, method, srv.url+path, r, nil)
		for _, want := range wants {
			if !strings.Contains(string(b), want) {
				t.Errorf("%s: no %s in %s", what, want, b)
			}
		}
	}
	check("catalog", "GET", "/api/exercises", nil, `"tags":[]`)
	check("native detail", "GET", "/api/exercises/levels?lang=go", nil, `"tags":[]`, `"cases":[]`, `"passed_levels":[]`)
	fr.result = runner.Result{Status: runner.StatusCompileError}
	check("compile error", "POST", "/api/exercises/adder/run", runBody("x", 1), `"levels":[]`, `"passed_levels":[]`)
	fr.result = runner.Result{Status: runner.StatusFailed, Levels: []runner.LevelResult{{Level: 1}}}
	check("level without cases", "POST", "/api/exercises/adder/run", runBody("x", 1), `"cases":[]`)
}

func TestDetailShowsOnlyUnlockedLevels(t *testing.T) {
	srv, _, _ := setup(t)
	d := getDetail(t, srv.url, "adder")
	if d.Unlocked != 1 || len(d.Statements) != 1 || len(d.Cases) != 1 || d.Attempt.ID == 0 {
		t.Fatalf("detail = %+v", d)
	}
	if d.Cases[0].Level != 1 || !strings.Contains(d.Statements[0], "a + b") || !strings.Contains(d.Code, "return 0") {
		t.Errorf("detail = %+v", d)
	}
}

func TestRunUnlocksNextLevel(t *testing.T) {
	srv, fr, now := setup(t)
	fr.result = passing(1)
	opened := getDetail(t, srv.url, "adder").Attempt
	*now = now.Add(4 * time.Minute)
	var out runOut
	code := call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("mine", 1), &out)
	if code != 200 || out.Unlocked != 2 || len(out.Passed) != 1 || out.Result.Status != runner.StatusPassed {
		t.Fatalf("status %d, out %+v", code, out)
	}
	if p := out.Passed[0]; p.Level != 1 || p.Runs != 1 || !p.PassedAt.Equal(*now) {
		t.Errorf("pass = %+v", p)
	}
	if !slices.Equal(fr.codes, []string{"mine"}) || !slices.Equal(fr.levels, []int{1}) {
		t.Errorf("runner got %q %v", fr.codes, fr.levels)
	}
	d := getDetail(t, srv.url, "adder")
	if d.Code != "mine" || d.Unlocked != 2 || len(d.Statements) != 2 || len(d.Cases) != 2 || d.Attempt != opened {
		t.Errorf("after run: %+v", d)
	}
}

func TestUnlockedStopsAtTheLastLevel(t *testing.T) {
	srv, fr, _ := setup(t)
	fr.result = passing(1, 2)
	var out runOut
	call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("x", 1), &out)
	if out.Unlocked != 2 {
		t.Errorf("unlocked = %d", out.Unlocked)
	}
	if d := getDetail(t, srv.url, "adder"); len(d.Statements) != 2 {
		t.Errorf("detail = %+v", d)
	}
}

func TestRunRefusesLockedLevel(t *testing.T) {
	srv, fr, _ := setup(t)
	for _, level := range []int{0, 2} {
		code := call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("x", level), nil)
		if code != 400 || len(fr.levels) != 0 {
			t.Errorf("level %d: status %d, runner called with %v", level, code, fr.levels)
		}
	}
}

func TestNewAttemptResetsCodeAndLevels(t *testing.T) {
	srv, fr, _ := setup(t)
	fr.result = passing(1)
	starter := getDetail(t, srv.url, "adder")
	call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("mine", 1), nil)
	var d detail
	if code := call(t, "POST", srv.url+"/api/exercises/adder/attempts", map[string]any{"lang": "go"}, &d); code != 200 {
		t.Fatalf("status %d", code)
	}
	if d.Unlocked != 1 || d.Code != starter.Code || len(d.Passed) != 0 || d.Attempt.ID == starter.Attempt.ID {
		t.Errorf("after reset: %+v", d)
	}
	if again := getDetail(t, srv.url, "adder"); again.Code != starter.Code || again.Attempt != d.Attempt {
		t.Errorf("reloaded: %+v", again)
	}
}

func TestAutosave(t *testing.T) {
	srv, _, _ := setup(t)
	if code := call(t, "PUT", srv.url+"/api/exercises/adder/code?lang=go", map[string]any{"code": "draft"}, nil); code != 204 {
		t.Fatalf("status %d", code)
	}
	if d := getDetail(t, srv.url, "adder"); d.Code != "draft" {
		t.Errorf("code = %q", d.Code)
	}
}

func TestRunUsesTheRunnerOfTheLanguage(t *testing.T) {
	exs := []*exercise.Exercise{{Slug: "both", Meta: exercise.Meta{Levels: 1, Mode: exercise.ModeCases, Languages: []string{"php", "go"}},
		Statements: []string{"s"}, Levels: []exercise.Level{{Level: 1}}}}
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	goRunner, phpRunner := &fakeRunner{}, &fakeRunner{}
	srv := httptest.NewServer(New(exs, st, runner.ByLanguage{"go": goRunner, "php": phpRunner}, time.Now).Handler(nil))
	t.Cleanup(srv.Close)
	body := map[string]any{"lang": "php", "code": "<?php", "level": 1}
	if code := call(t, "POST", srv.URL+"/api/exercises/both/run", body, nil); code != 200 {
		t.Fatalf("status %d", code)
	}
	if len(phpRunner.codes) != 1 || len(goRunner.codes) != 0 {
		t.Errorf("php ran %d times, go %d times", len(phpRunner.codes), len(goRunner.codes))
	}
	var d struct {
		Lang string `json:"lang"`
	}
	if code := call(t, "GET", srv.URL+"/api/exercises/both", nil, &d); code != 200 || d.Lang != "php" {
		t.Errorf("without a language: status %d, language %q, want the exercise's first", code, d.Lang)
	}
}

func TestNotFound(t *testing.T) {
	srv, fr, _ := setup(t)
	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{"GET", "/api/exercises/nope?lang=go", nil},
		{"GET", "/api/exercises/nope", nil},
		{"GET", "/api/exercises/adder?lang=php", nil},
		{"PUT", "/api/exercises/nope/code?lang=go", map[string]any{"code": "x"}},
		{"PUT", "/api/exercises/adder/code?lang=php", map[string]any{"code": "x"}},
		{"POST", "/api/exercises/nope/run", runBody("x", 1)},
		{"POST", "/api/exercises/adder/run", map[string]any{"lang": "php", "code": "x", "level": 1}},
		{"POST", "/api/exercises/nope/attempts", map[string]any{"lang": "go"}},
		{"POST", "/api/exercises/adder/attempts", map[string]any{"lang": "php"}},
	} {
		var out map[string]string
		if code := call(t, tc.method, srv.url+tc.path, tc.body, &out); code != 404 || out["error"] == "" {
			t.Errorf("%s %s: %d %v", tc.method, tc.path, code, out)
		}
	}
	if len(fr.levels) != 0 {
		t.Errorf("runner called with %v", fr.levels)
	}
}

func TestMalformedBody(t *testing.T) {
	srv, fr, _ := setup(t)
	for _, tc := range []struct{ method, path string }{
		{"PUT", "/api/exercises/adder/code?lang=go"},
		{"POST", "/api/exercises/adder/run"},
		{"POST", "/api/exercises/adder/attempts"},
	} {
		code, b := send(t, tc.method, srv.url+tc.path, strings.NewReader("{not json"), nil)
		if code != 400 || !strings.Contains(string(b), `"error":"bad body: `) {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, code, b)
		}
	}
	if len(fr.levels) != 0 {
		t.Errorf("runner called with %v", fr.levels)
	}
}

func TestCancelledRunIsNotRecorded(t *testing.T) {
	srv, fr, _ := setup(t)
	fr.result = passing(1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequestWithContext(ctx, "POST", "http://127.0.0.1/api/exercises/adder/run", encode(t, runBody("x", 1)))
	srv.handler.ServeHTTP(httptest.NewRecorder(), req)
	if len(fr.levels) != 1 {
		t.Fatalf("runner called with %v", fr.levels)
	}
	if d := getDetail(t, srv.url, "adder"); d.Unlocked != 1 || len(d.Passed) != 0 {
		t.Errorf("after cancelled run: %+v", d)
	}
	var out runOut
	call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("x", 1), &out)
	if len(out.Passed) != 1 || out.Passed[0].Runs != 1 {
		t.Errorf("passed = %+v", out.Passed)
	}
}

func TestRunnerFailureIs500(t *testing.T) {
	srv, fr, _ := setup(t)
	fr.err = errors.New("go toolchain not found")
	var out map[string]string
	code := call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("kept", 1), &out)
	if code != 500 || out["error"] != "go toolchain not found" {
		t.Errorf("status %d, out %v", code, out)
	}
	if d := getDetail(t, srv.url, "adder"); d.Code != "kept" {
		t.Errorf("code = %q", d.Code)
	}
}

func TestUnsuccessfulResultsAre200(t *testing.T) {
	srv, fr, _ := setup(t)
	for _, status := range []string{runner.StatusCompileError, runner.StatusFailed, runner.StatusTimeout} {
		fr.result = runner.Result{Status: status, Output: "boom"}
		var out runOut
		code := call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("x", 1), &out)
		if code != 200 || out.Result.Status != status || out.Result.Output != "boom" || out.Unlocked != 1 {
			t.Errorf("%s: status %d, out %+v", status, code, out)
		}
	}
}

func TestRunRecordsCaseCounts(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "p.db")
	srv := setupDB(t, dbPath)
	srv.runner.result = runner.Result{Status: runner.StatusFailed, Levels: []runner.LevelResult{
		{Level: 1, Cases: []runner.CaseResult{{Passed: true}, {Passed: false}}},
		{Level: 2, Cases: []runner.CaseResult{{Passed: true}}},
	}}
	call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("x", 1), nil)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var level, passed, total int
	var status string
	if err := db.QueryRow(`SELECT level, status, passed, total FROM runs`).Scan(&level, &status, &passed, &total); err != nil {
		t.Fatal(err)
	}
	if level != 1 || status != runner.StatusFailed || passed != 2 || total != 3 {
		t.Errorf("run = level %d %s %d/%d", level, status, passed, total)
	}
}

func TestCrossSiteRequestsAreRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		header  map[string]string
		allowed bool
	}{
		"cross-site":     {map[string]string{"Sec-Fetch-Site": "cross-site"}, false},
		"foreign origin": {map[string]string{"Origin": "http://evil.example"}, false},
		"same-origin":    {map[string]string{"Sec-Fetch-Site": "same-origin"}, true},
		"no headers":     {nil, true},
	} {
		t.Run(name, func(t *testing.T) {
			srv, fr, _ := setup(t)
			fr.result = passing(1)
			code, b := send(t, "POST", srv.url+"/api/exercises/adder/run", encode(t, runBody("x", 1)), tc.header)
			wantCode, wantRuns := http.StatusForbidden, 0
			if tc.allowed {
				wantCode, wantRuns = http.StatusOK, 1
			}
			if code != wantCode || len(fr.levels) != wantRuns {
				t.Errorf("status %d, %d runs: %s", code, len(fr.levels), b)
			}
		})
	}
}

func TestStaticWithoutIndex(t *testing.T) {
	for name, h := range map[string]http.Handler{
		"nil":      New(nil, nil, nil, time.Now).Handler(nil),
		"no index": New(nil, nil, nil, time.Now).Handler(fstest.MapFS{".keep": {}}),
	} {
		for _, path := range []string{"/", "/e/adder", "/.keep"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1"+path, nil))
			if w.Code != 404 || !strings.Contains(w.Body.String(), "UI not built") {
				t.Errorf("%s %s: %d %q", name, path, w.Code, w.Body)
			}
		}
	}
}

func TestStaticServesAssetsAndClientRoutes(t *testing.T) {
	h := New(nil, nil, nil, time.Now).Handler(fstest.MapFS{
		"index.html":    {Data: []byte("<title>app</title>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	})
	for path, want := range map[string]string{
		"/":              "<title>app</title>",
		"/e/adder":       "<title>app</title>",
		"/assets/app.js": "console.log(1)",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1"+path, nil))
		if w.Code != 200 || w.Body.String() != want {
			t.Errorf("%s: %d %q", path, w.Code, w.Body)
		}
	}
}

func TestOnlyLoopbackHostsAreServed(t *testing.T) {
	for host, allowed := range map[string]bool{
		"localhost:8787":              true,
		"127.0.0.1:8787":              true,
		"[::1]:8787":                  true,
		"localhost":                   true,
		"[::1]":                       true,
		"evil.example:8787":           false,
		"localhost.evil.example:8787": false,
		"127.0.0.1.evil.example:8787": false,
		"evil.localhost:8787":         false,
		"192.168.1.10:8787":           false,
		"":                            false,
	} {
		for name, origin := range map[string]string{"matching origin": "http://" + host, "no origin": ""} {
			t.Run(host+" "+name, func(t *testing.T) {
				srv, fr, _ := setup(t)
				fr.result = passing(1)
				req := httptest.NewRequest("POST", "/api/exercises/adder/run", encode(t, runBody("x", 1)))
				req.Host = host
				if origin != "" {
					req.Header.Set("Origin", origin)
				}
				w := httptest.NewRecorder()
				srv.handler.ServeHTTP(w, req)
				wantCode, wantRuns := http.StatusForbidden, 0
				if allowed {
					wantCode, wantRuns = http.StatusOK, 1
				}
				if w.Code != wantCode || len(fr.levels) != wantRuns {
					t.Errorf("status %d, %d runs: %s", w.Code, len(fr.levels), w.Body)
				}
				if !allowed && !strings.Contains(w.Body.String(), `"error":`) {
					t.Errorf("body %s", w.Body)
				}
			})
		}
	}
}

func TestMissingCodeKeepsTheDraft(t *testing.T) {
	srv, fr, _ := setup(t)
	call(t, "PUT", srv.url+"/api/exercises/adder/code?lang=go", map[string]any{"code": "draft"}, nil)
	for _, tc := range []struct{ method, path, body string }{
		{"PUT", "/api/exercises/adder/code?lang=go", `{}`},
		{"PUT", "/api/exercises/adder/code?lang=go", `null`},
		{"PUT", "/api/exercises/adder/code?lang=go", `{"code":null}`},
		{"POST", "/api/exercises/adder/run", `{"lang":"go","level":1}`},
		{"POST", "/api/exercises/adder/run", `null`},
		{"POST", "/api/exercises/adder/run", `{"lang":"go","level":1,"code":null}`},
	} {
		code, b := send(t, tc.method, srv.url+tc.path, strings.NewReader(tc.body), nil)
		if code != 400 || !strings.Contains(string(b), `"error":"bad body: `) {
			t.Errorf("%s %s: %d %s", tc.method, tc.body, code, b)
		}
		if d := getDetail(t, srv.url, "adder"); d.Code != "draft" {
			t.Errorf("%s %s: code = %q", tc.method, tc.body, d.Code)
		}
	}
	if len(fr.levels) != 0 {
		t.Errorf("runner called with %v", fr.levels)
	}
}

func TestEmptyCodeIsValid(t *testing.T) {
	srv, fr, _ := setup(t)
	if code := call(t, "PUT", srv.url+"/api/exercises/adder/code?lang=go", map[string]any{"code": ""}, nil); code != 204 {
		t.Errorf("save: %d", code)
	}
	if d := getDetail(t, srv.url, "adder"); d.Code != "" {
		t.Errorf("code = %q", d.Code)
	}
	if code := call(t, "POST", srv.url+"/api/exercises/adder/run", runBody("", 1), nil); code != 200 || !slices.Equal(fr.codes, []string{""}) {
		t.Errorf("run: %d, runner got %q", code, fr.codes)
	}
}

type apiRequest struct{ method, path, body string }

func save(code string) apiRequest {
	return apiRequest{"PUT", "/api/exercises/adder/code?lang=go", `{"code":"` + code + `"}`}
}

func runLevel1(code string) apiRequest {
	return apiRequest{"POST", "/api/exercises/adder/run", `{"lang":"go","level":1,"code":"` + code + `"}`}
}

func (e env) begin(r apiRequest) <-chan int {
	status := make(chan int, 1)
	go func() {
		w := httptest.NewRecorder()
		e.handler.ServeHTTP(w, httptest.NewRequest(r.method, "http://127.0.0.1"+r.path, strings.NewReader(r.body)))
		status <- w.Code
	}()
	return status
}

func TestWritesLandInArrivalOrder(t *testing.T) {
	const timeToOvertake = 200 * time.Millisecond
	adder, err := exercise.Load("../runner/golang/testdata/adder")
	if err != nil {
		t.Fatal(err)
	}
	starter, err := adder.Starter("go")
	if err != nil {
		t.Fatal(err)
	}
	reset := apiRequest{"POST", "/api/exercises/adder/attempts", `{"lang":"go"}`}
	for name, tc := range map[string]struct {
		first, second apiRequest
		want          string
	}{
		"save then save":  {save("old"), save("new"), "new"},
		"run then save":   {runLevel1("old"), save("new"), "new"},
		"run then reset":  {runLevel1("old"), reset, starter},
		"reset then save": {reset, save("new"), "new"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			entered, release := make(chan struct{}), make(chan struct{})
			var called atomic.Bool
			srv := setupWith(t, ":memory:", &fakeRunner{}, func() time.Time {
				if called.CompareAndSwap(false, true) {
					close(entered)
					<-release
				}
				return start
			})
			first := srv.begin(tc.first)
			<-entered
			second := srv.begin(tc.second)
			var secondStatus int
			select {
			case secondStatus = <-second:
			case <-time.After(timeToOvertake):
			}
			close(release)
			firstStatus := <-first
			if secondStatus == 0 {
				secondStatus = <-second
			}
			if firstStatus >= 400 || secondStatus >= 400 {
				t.Fatalf("status %d, then %d", firstStatus, secondStatus)
			}
			if d := getDetail(t, srv.url, "adder"); d.Code != tc.want {
				t.Errorf("code = %q, want the second request's %q", d.Code, tc.want)
			}
		})
	}
}

type heldRunner struct{ started, release chan struct{} }

func (h heldRunner) Run(context.Context, *exercise.Exercise, string, int) (runner.Result, error) {
	close(h.started)
	<-h.release
	return passing(1), nil
}

func TestSaveDoesNotWaitForARun(t *testing.T) {
	const saveLimit = 10 * time.Second
	held := heldRunner{started: make(chan struct{}), release: make(chan struct{})}
	srv := setupWith(t, ":memory:", held, func() time.Time { return start })
	running := srv.begin(runLevel1("submitted"))
	<-held.started
	select {
	case code := <-srv.begin(save("typed during the run")):
		if code != 204 {
			t.Errorf("save: %d", code)
		}
	case <-time.After(saveLimit):
		t.Error("the save waited for the run")
	}
	close(held.release)
	if code := <-running; code != 200 {
		t.Errorf("run: %d", code)
	}
	if d := getDetail(t, srv.url, "adder"); d.Code != "typed during the run" {
		t.Errorf("code = %q", d.Code)
	}
}
