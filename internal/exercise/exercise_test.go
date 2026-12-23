package exercise

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadCases(t *testing.T) {
	e, err := Load("testdata/ok-cases")
	if err != nil {
		t.Fatal(err)
	}
	if e.Slug != "ok-cases" || e.Meta.Levels != 2 || len(e.Statements) != 2 || len(e.Levels) != 2 {
		t.Fatalf("unexpected exercise: %+v", e)
	}
	if e.Statements[1] != "Also handle negatives.\n" && e.Statements[1] != "Also handle negatives." {
		t.Errorf("statement 2 = %q", e.Statements[1])
	}
	code, err := e.Starter("go")
	if err != nil || !strings.Contains(code, "return 0") {
		t.Errorf("starter = %q, %v", code, err)
	}
	if !e.HasLanguage("go") || e.HasLanguage("php") {
		t.Error("HasLanguage wrong")
	}
}

func TestResolveArg(t *testing.T) {
	e, err := Load("testdata/ok-cases")
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.ResolveArg(json.RawMessage(`{"$file": "big.json"}`))
	if err != nil || strings.TrimSpace(string(got)) != "5" {
		t.Errorf("file arg = %s, %v", got, err)
	}
	got, err = e.ResolveArg(json.RawMessage(`{"a": 1}`))
	if err != nil || string(got) != `{"a": 1}` {
		t.Errorf("plain object arg = %s, %v", got, err)
	}
}

func TestResolveArgRefusesEscape(t *testing.T) {
	root := t.TempDir()
	copyFixture(t, root, "ok-cases")
	if err := os.WriteFile(filepath.Join(root, "escape.json"), []byte("5"), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := Load(filepath.Join(root, "ok-cases"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.ResolveArg(json.RawMessage(`{"$file": "../escape.json"}`))
	if err == nil || !strings.Contains(err.Error(), "must be a file name") {
		t.Errorf("a $file outside the exercise must be refused, got %s, %v", got, err)
	}
}

func TestLoadNative(t *testing.T) {
	e, err := Load("testdata/ok-native")
	if err != nil {
		t.Fatal(err)
	}
	if e.Meta.Mode != ModeNative || len(e.Levels) != 0 {
		t.Errorf("native exercise loaded as %+v", e)
	}
	if !strings.HasSuffix(e.NativeTestPath("go"), "go/ok-native_test.go") {
		t.Errorf("test path = %s", e.NativeTestPath("go"))
	}
}

func TestLoadRejects(t *testing.T) {
	for dir, want := range map[string]string{
		"bad-missing-statement": "level-2.md",
		"bad-level-count":       "cases.json has 1 levels",
		"bad-mode":              "unknown mode",
		"bad-no-starter":        "has no starter",
		"bad-no-expect":         "has no expect",
		"bad-no-steps":          "has no steps",
	} {
		_, err := Load("testdata/" + dir)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want mention of %q", dir, err, want)
		}
	}
}

func TestLoadAllSkipsNonExercises(t *testing.T) {
	root := t.TempDir()
	copyFixture(t, root, "ok-native")
	copyFixture(t, root, "ok-cases")
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "drafts"), 0o755); err != nil {
		t.Fatal(err)
	}
	all, err := LoadAll(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := slugs(all); !slices.Equal(got, []string{"ok-cases", "ok-native"}) {
		t.Errorf("slugs = %v", got)
	}
}

func TestLoadAllReportsBrokenAndReturnsGood(t *testing.T) {
	root := t.TempDir()
	copyFixture(t, root, "bad-mode")
	copyFixture(t, root, "ok-cases")
	all, err := LoadAll(root)
	if err == nil || !strings.Contains(err.Error(), "unknown mode") {
		t.Errorf("err = %v, want the broken exercise reported", err)
	}
	if got := slugs(all); !slices.Equal(got, []string{"ok-cases"}) {
		t.Errorf("slugs = %v", got)
	}
}

func copyFixture(t *testing.T, root, name string) {
	t.Helper()
	if err := os.CopyFS(filepath.Join(root, name), os.DirFS(filepath.Join("testdata", name))); err != nil {
		t.Fatal(err)
	}
}

func slugs(all []*Exercise) []string {
	var out []string
	for _, e := range all {
		out = append(out, e.Slug)
	}
	return out
}

func withMeta(t *testing.T, change func(*Meta)) string {
	t.Helper()
	root := t.TempDir()
	copyFixture(t, root, "ok-cases")
	dir := filepath.Join(root, "ok-cases")
	var m Meta
	if err := readJSON(filepath.Join(dir, "meta.json"), &m); err != nil {
		t.Fatal(err)
	}
	change(&m)
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func addPHP(t *testing.T, dir string) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(dir, "php"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"starter", "solution"} {
		if err := os.WriteFile(filepath.Join(dir, "php", name+".php"), []byte("<?php // "+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoadPHP(t *testing.T) {
	dir := withMeta(t, func(m *Meta) { m.Languages = []string{"go", "php"} })
	addPHP(t, dir)
	e, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	starter, err := e.Starter("php")
	if err != nil || starter != "<?php // starter" {
		t.Errorf("starter = %q, %v", starter, err)
	}
	solution, err := e.Solution("php")
	if err != nil || solution != "<?php // solution" {
		t.Errorf("solution = %q, %v", solution, err)
	}
}

func TestLoadRejectsLanguages(t *testing.T) {
	for want, change := range map[string]func(*Meta){
		`unknown language "cobol"`:       func(m *Meta) { m.Languages = []string{"cobol"} },
		"php exercises need cases mode":  func(m *Meta) { m.Languages, m.Mode = []string{"php"}, ModeNative },
		"php exercises cannot use a con": func(m *Meta) { m.Languages, m.Constructor = []string{"php"}, "New" },
	} {
		dir := withMeta(t, change)
		addPHP(t, dir)
		if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want mention of %q", err, want)
		}
	}
}
