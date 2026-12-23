package golang

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/runner/proc"
)

// Verdicts are read from the end of the event stream, so a stream cut at this size fails the tests it cut off.
const maxStream = 8 << 20

const maxEventLine = 1 << 20

const (
	testUnfinished = "the test did not finish"
	testNotRun     = "the test did not run"
)

var levelTest = regexp.MustCompile(`^TestLevel(\d+)$`)

type testEvent struct {
	Action string `json:"Action"`
	Test   string `json:"Test"`
	Output string `json:"Output"`
}

type testRun struct {
	output   strings.Builder
	reported bool
	failed   bool
}

type testStream struct {
	tests   map[string]*testRun
	stray   strings.Builder
	printed strings.Builder
}

func testLevel(name string) int {
	if m := levelTest.FindStringSubmatch(name); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 1
}

// The names come from the source because the submission can write to anything the test binary prints.
func testNames(path string) ([]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && isTest(fn) {
			names = append(names, fn.Name.Name)
		}
	}
	return names, nil
}

func isTest(fn *ast.FuncDecl) bool {
	rest, ok := strings.CutPrefix(fn.Name.Name, "Test")
	first, _ := utf8.DecodeRuneInString(rest)
	params := fn.Type.Params.List
	if !ok || unicode.IsLower(first) || fn.Recv != nil || fn.Type.Results != nil || len(params) != 1 || len(params[0].Names) > 1 {
		return false
	}
	ptr, ok := params[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch t := ptr.X.(type) {
	case *ast.Ident:
		return t.Name == "T"
	case *ast.SelectorExpr:
		return t.Sel.Name == "T"
	}
	return false
}

func selectTests(ex *exercise.Exercise, level int) (selected, patterns []string, err error) {
	names, err := testNames(ex.NativeTestPath("go"))
	if err != nil {
		return nil, nil, err
	}
	for _, name := range names {
		n := testLevel(name)
		if n < 1 {
			return nil, nil, fmt.Errorf("%s: %s names no level", ex.Slug, name)
		}
		if n <= level {
			selected = append(selected, name)
			patterns = append(patterns, regexp.QuoteMeta(name))
		}
	}
	if len(selected) == 0 {
		return nil, nil, fmt.Errorf("%s has no tests up to level %d", ex.Slug, level)
	}
	return selected, patterns, nil
}

func (r *Runner) runNative(ctx context.Context, dir string, ex *exercise.Exercise, code string, level int) (runner.Result, error) {
	selected, patterns, err := selectTests(ex, level)
	if err != nil {
		return runner.Result{}, err
	}
	testSrc, err := os.ReadFile(ex.NativeTestPath("go"))
	if err != nil {
		return runner.Result{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, ex.Slug+".go"), []byte(code), 0o644); err != nil {
		return runner.Result{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, ex.Slug+"_test.go"), testSrc, 0o644); err != nil {
		return runner.Result{}, err
	}
	build := command(ctx, dir, nil, nil, proc.MaxOutput, r.goBin(), "test", "-c", "-o", "t.test", ".")
	if build.TimedOut {
		return runner.Result{Status: runner.StatusTimeout, Output: build.Shown()}, nil
	}
	if err := build.StartError(); err != nil {
		return runner.Result{}, err
	}
	if build.Err != nil {
		return runner.Result{Status: runner.StatusCompileError, Output: build.Shown()}, nil
	}
	bin := filepath.Join(dir, "t.test")
	pattern := "^(" + strings.Join(patterns, "|") + ")$"
	tr := command(ctx, dir, nil, nil, maxStream, r.goBin(), "tool", "test2json", "-t", bin, "-test.v=test2json", "-test.run", pattern)
	stream := readStream(tr.Output)
	if tr.TimedOut {
		tr.Output = []byte(stream.printed.String())
		return runner.Result{Status: runner.StatusTimeout, Output: tr.Shown()}, nil
	}
	if err := tr.StartError(); err != nil {
		return runner.Result{}, err
	}
	res := gradeNative(stream, selected, level)
	if tr.Truncated {
		res.Output += proc.TruncationMarker
	}
	return res, nil
}

func readStream(b []byte) *testStream {
	s := &testStream{tests: map[string]*testRun{}}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, maxEventLine)
	for sc.Scan() {
		var ev testEvent
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			s.stray.WriteString(sc.Text() + "\n")
			s.printed.WriteString(sc.Text() + "\n")
			continue
		}
		framing := strings.HasPrefix(ev.Output, "=== ") || strings.HasPrefix(ev.Output, "--- ")
		if ev.Action == "output" && !framing {
			s.printed.WriteString(ev.Output)
		}
		if ev.Test == "" {
			if ev.Action == "output" {
				s.stray.WriteString(ev.Output)
			}
			continue
		}
		name, _, subtest := strings.Cut(ev.Test, "/")
		t := s.tests[name]
		if t == nil {
			t = &testRun{}
			s.tests[name] = t
		}
		switch {
		case subtest:
			// Subtest framing is indented, and its verdict must not count as the parent's.
			trimmed := strings.TrimLeft(ev.Output, " ")
			if ev.Action == "output" && !strings.HasPrefix(trimmed, "=== ") && !strings.HasPrefix(trimmed, "--- ") {
				t.output.WriteString(ev.Output)
			}
		case ev.Action == "output":
			// test2json invents a verdict for a test the binary exited in; only the "---" line comes from the test.
			if strings.HasPrefix(ev.Output, "--- ") && strings.Contains(ev.Output, ": "+name+" (") {
				t.reported = true
			}
			if !framing {
				t.output.WriteString(ev.Output)
			}
		case ev.Action == "fail":
			t.failed = true
		}
	}
	return s
}

func gradeNative(s *testStream, selected []string, level int) runner.Result {
	levels := make([]runner.LevelResult, level)
	for i := range levels {
		levels[i] = runner.LevelResult{Level: i + 1}
	}
	for _, name := range selected {
		cr := runner.CaseResult{Name: name}
		switch t := s.tests[name]; {
		case t == nil:
			cr.Error = testNotRun
		case !t.reported:
			cr.Error = strings.TrimSpace(testUnfinished + "\n" + proc.Trim([]byte(t.output.String())))
		case t.failed:
			cr.Error = proc.Trim([]byte(t.output.String()))
		default:
			cr.Passed = true
		}
		lr := &levels[testLevel(name)-1]
		lr.Cases = append(lr.Cases, cr)
	}
	res := runner.Result{Status: runner.StatusPassed, Output: proc.Trim([]byte(s.stray.String())), Levels: levels}
	for i := range levels {
		levels[i].Passed = len(levels[i].Cases) > 0
		for _, c := range levels[i].Cases {
			levels[i].Passed = levels[i].Passed && c.Passed
		}
		if !levels[i].Passed {
			res.Status = runner.StatusFailed
		}
	}
	return res
}
