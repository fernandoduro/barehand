package exercise

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	ModeCases  = "cases"
	ModeNative = "native"
)

var extensions = map[string]string{"go": ".go", "php": ".php"}

type Meta struct {
	Title       string   `json:"title"`
	Source      string   `json:"source"`
	Difficulty  string   `json:"difficulty"`
	Tags        []string `json:"tags"`
	Levels      int      `json:"levels"`
	Mode        string   `json:"mode"`
	Constructor string   `json:"constructor,omitempty"`
	Functions   []string `json:"functions,omitempty"`
	Languages   []string `json:"languages"`
}

type Step struct {
	Call   []json.RawMessage `json:"call"`
	Expect json.RawMessage   `json:"expect"`
}

type Case struct {
	Name  string `json:"name"`
	Steps []Step `json:"steps"`
}

type Level struct {
	Level int    `json:"level"`
	Cases []Case `json:"cases"`
}

type Exercise struct {
	Slug       string
	Dir        string
	Meta       Meta
	Statements []string
	Levels     []Level
}

func Load(dir string) (*Exercise, error) {
	e := &Exercise{Slug: filepath.Base(dir), Dir: dir}
	if err := readJSON(filepath.Join(dir, "meta.json"), &e.Meta); err != nil {
		return nil, err
	}
	if err := e.validateMeta(); err != nil {
		return nil, fmt.Errorf("%s: %w", e.Slug, err)
	}
	for n := 1; n <= e.Meta.Levels; n++ {
		b, err := os.ReadFile(filepath.Join(dir, "statement", fmt.Sprintf("level-%d.md", n)))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Slug, err)
		}
		e.Statements = append(e.Statements, string(b))
	}
	for _, lang := range e.Meta.Languages {
		for _, name := range []string{"starter", "solution"} {
			if _, err := os.Stat(e.langPath(lang, name)); err != nil {
				return nil, fmt.Errorf("%s: language %s has no %s", e.Slug, lang, name)
			}
		}
		if e.Meta.Mode == ModeNative {
			if _, err := os.Stat(e.NativeTestPath(lang)); err != nil {
				return nil, fmt.Errorf("%s: native mode needs %s", e.Slug, e.NativeTestPath(lang))
			}
		}
	}
	if e.Meta.Mode == ModeCases {
		var file struct {
			Levels []Level `json:"levels"`
		}
		if err := readJSON(filepath.Join(dir, "cases.json"), &file); err != nil {
			return nil, err
		}
		e.Levels = file.Levels
		if err := e.validateCases(); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Slug, err)
		}
	}
	return e, nil
}

func (e *Exercise) validateMeta() error {
	switch {
	case e.Meta.Mode != ModeCases && e.Meta.Mode != ModeNative:
		return fmt.Errorf("unknown mode %q", e.Meta.Mode)
	case e.Meta.Levels < 1:
		return errors.New("levels must be at least 1")
	case len(e.Meta.Languages) == 0:
		return errors.New("no languages")
	case e.Meta.Mode == ModeCases && e.Meta.Constructor == "" && len(e.Meta.Functions) == 0:
		return errors.New("cases mode needs a constructor or functions")
	}
	for _, lang := range e.Meta.Languages {
		switch {
		case extensions[lang] == "":
			return fmt.Errorf("unknown language %q", lang)
		case lang == "php" && e.Meta.Mode == ModeNative:
			return errors.New("php exercises need cases mode")
		case lang == "php" && e.Meta.Constructor != "":
			return errors.New("php exercises cannot use a constructor")
		}
	}
	return nil
}

func (e *Exercise) validateCases() error {
	if len(e.Levels) != e.Meta.Levels {
		return fmt.Errorf("cases.json has %d levels, meta.json says %d levels", len(e.Levels), e.Meta.Levels)
	}
	for i, l := range e.Levels {
		if l.Level != i+1 {
			return fmt.Errorf("cases.json levels out of order at %d", l.Level)
		}
		if len(l.Cases) == 0 {
			return fmt.Errorf("level %d has no cases", l.Level)
		}
		for _, c := range l.Cases {
			if len(c.Steps) == 0 {
				return fmt.Errorf("level %d case %q has no steps", l.Level, c.Name)
			}
			for s, step := range c.Steps {
				if len(step.Call) == 0 {
					return fmt.Errorf("level %d case %q step %d has no call", l.Level, c.Name, s)
				}
				if len(step.Expect) == 0 {
					return fmt.Errorf("level %d case %q step %d has no expect", l.Level, c.Name, s)
				}
			}
		}
	}
	return nil
}

func LoadAll(root string) ([]*Exercise, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var all []*Exercise
	var errs []error
	for _, ent := range entries {
		dir := filepath.Join(root, ent.Name())
		if !ent.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, "meta.json")); err != nil {
			continue
		}
		e, err := Load(dir)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		all = append(all, e)
	}
	slices.SortFunc(all, func(a, b *Exercise) int { return strings.Compare(a.Slug, b.Slug) })
	return all, errors.Join(errs...)
}

func (e *Exercise) HasLanguage(lang string) bool { return slices.Contains(e.Meta.Languages, lang) }

func (e *Exercise) Starter(lang string) (string, error) { return e.langFile(lang, "starter") }

func (e *Exercise) Solution(lang string) (string, error) { return e.langFile(lang, "solution") }

func (e *Exercise) NativeTestPath(lang string) string {
	return filepath.Join(e.Dir, lang, e.Slug+"_test.go")
}

func (e *Exercise) langPath(lang, name string) string {
	return filepath.Join(e.Dir, lang, name+extensions[lang])
}

func (e *Exercise) langFile(lang, name string) (string, error) {
	if !e.HasLanguage(lang) {
		return "", fmt.Errorf("%s has no %s version", e.Slug, lang)
	}
	b, err := os.ReadFile(e.langPath(lang, name))
	return string(b), err
}

func (e *Exercise) ResolveArg(raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return raw, nil
	}
	var ref struct {
		File string `json:"$file"`
	}
	if err := json.Unmarshal(trimmed, &ref); err != nil || ref.File == "" {
		return raw, nil
	}
	if ref.File != filepath.Base(ref.File) {
		return nil, fmt.Errorf("$file %q must be a file name inside %s", ref.File, e.Slug)
	}
	return os.ReadFile(filepath.Join(e.Dir, ref.File))
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
