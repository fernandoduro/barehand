package phplang

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"barehand/internal/exercise"
	"barehand/internal/runner"
)

const starter = "<?php\n\nfunction add_up($a, $b) {\n    return 0;\n}\n\nfunction shape(array $p): string {\n    return '';\n}\n"

// newExercise makes one case per step; a step is a JSON call and its expected results.
func newExercise(t *testing.T, steps ...[2]string) *exercise.Exercise {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "php"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "php", "starter.php"), []byte(starter), 0o644); err != nil {
		t.Fatal(err)
	}
	level := exercise.Level{Level: 1}
	for i, s := range steps {
		var call []json.RawMessage
		if err := json.Unmarshal([]byte(s[0]), &call); err != nil {
			t.Fatal(err)
		}
		level.Cases = append(level.Cases, exercise.Case{Name: fmt.Sprint("case ", i), Steps: []exercise.Step{{Call: call, Expect: json.RawMessage(s[1])}}})
	}
	return &exercise.Exercise{Slug: "fixture", Dir: dir, Levels: []exercise.Level{level},
		Meta: exercise.Meta{Levels: 1, Mode: exercise.ModeCases, Functions: []string{"add_up", "shape"}, Languages: []string{"php"}}}
}

var addsUp = [2]string{`["add_up", 2, 3]`, `[5]`}

func run(t *testing.T, e *exercise.Exercise, code string) runner.Result {
	t.Helper()
	res, err := (&Runner{Timeout: 2 * time.Minute}).Run(context.Background(), e, code, 1)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func onlyCase(t *testing.T, res runner.Result) runner.CaseResult {
	t.Helper()
	if len(res.Levels) != 1 || len(res.Levels[0].Cases) != 1 {
		t.Fatalf("status %s, output %q, levels %+v", res.Status, res.Output, res.Levels)
	}
	return res.Levels[0].Cases[0]
}

func TestSolutionPasses(t *testing.T) {
	res := run(t, newExercise(t, addsUp, [2]string{`["addUp", 1, 1]`, `[2]`}), "<?php\nfunction add_up($a, $b) { return $a + $b; }\n")
	if res.Status != runner.StatusPassed || len(res.PassedLevels()) != 1 {
		t.Errorf("got %+v", res)
	}
}

func TestStarterFailsWithDetail(t *testing.T) {
	res := run(t, newExercise(t, addsUp), starter)
	c := onlyCase(t, res)
	if res.Status != runner.StatusFailed || c.Passed || c.Call != `["add_up",2,3]` || c.Expect != "[5]" || c.Got != "[0]" {
		t.Errorf("status %s, case %+v", res.Status, c)
	}
}

func TestValues(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		step [2]string
		pass bool
	}{
		"a float is not an integer":  {`function add_up($a, $b) { return floor(5.5); }`, addsUp, false},
		"objects arrive as arrays":   {`function shape(array $p): string { return $p["name"]; }`, [2]string{`["shape", {"name": "x"}]`, `["x"]`}, true},
		"lists come back as lists":   {`function shape($p) { return array_reverse($p); }`, [2]string{`["shape", [1, 2]]`, `[[2, 1]]`}, true},
		"void returns nothing":       {`function shape($p): void {}`, [2]string{`["shape", []]`, `[]`}, true},
		"a string is not an integer": {`function add_up($a, $b) { return "5"; }`, addsUp, false},
		"optional parameters":        {`function add_up($a, $b, $c = 0) { return $a + $b + $c; }`, addsUp, true},
		"variadic parameters":        {`function add_up(...$n) { return array_sum($n); }`, addsUp, true},
		"parameters by reference":    {`function shape(array &$p) { sort($p); return $p; }`, [2]string{`["shape", [2, 1]]`, `[[1, 2]]`}, true},
		"globals":                    {`$base = 5; function add_up($a, $b) { global $base; return $base; }`, addsUp, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := run(t, newExercise(t, tc.step), "<?php\n"+tc.body)
			if c := onlyCase(t, res); c.Passed != tc.pass || c.Error != "" && tc.pass {
				t.Errorf("case %+v, output %q", c, res.Output)
			}
		})
	}
}

func TestCaseErrors(t *testing.T) {
	for name, tc := range map[string]struct{ body, want string }{
		"exception":          {`function add_up($a, $b) { throw new InvalidArgumentException("boom"); }`, "InvalidArgumentException: boom"},
		"error":              {`function add_up($a, $b) { return intdiv($a, 0); }`, "DivisionByZeroError: Division by zero"},
		"missing function":   {`function add($a, $b) { return 5; }`, `no function named "add_up", expected function add_up($a, $b)`},
		"too few parameters": {`function add_up($a) { return 5; }`, "add_up accepts 1 argument but the step passes 2; expected function add_up($a, $b)"},
		"too many required":  {`function add_up($a, $b, $c) { return 5; }`, "add_up requires 3 arguments but the step passes 2; expected function add_up($a, $b)"},
		"not JSON":           {`function add_up($a, $b) { return NAN; }`, "add_up returned a value that is not JSON: Inf and NaN cannot be JSON encoded"},
		"invalid UTF-8":      {`function add_up($a, $b) { throw new Exception("\xff"); }`, "Exception: \ufffd"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := run(t, newExercise(t, addsUp), "<?php\n"+tc.body)
			if c := onlyCase(t, res); res.Status != runner.StatusFailed || c.Passed || c.Error != tc.want {
				t.Errorf("status %s, error %q, want %q", res.Status, c.Error, tc.want)
			}
		})
	}
}

func TestExceptionFailsOnlyItsCase(t *testing.T) {
	res := run(t, newExercise(t, addsUp, [2]string{`["add_up", 0, 1]`, `[1]`}, addsUp),
		"<?php\nfunction add_up($a, $b) { if ($a === 0) throw new Exception('no'); return $a + $b; }\n")
	cases := res.Levels[0].Cases
	if !cases[0].Passed || cases[1].Passed || !cases[2].Passed {
		t.Errorf("cases %+v", cases)
	}
}

func TestCompileErrors(t *testing.T) {
	for name, tc := range map[string]struct{ code, want string }{
		"syntax":      {"<?php\nfunction add_up($a, $b) { return ; ; + }\n", "in main.php on line 2"},
		"no open tag": {"function add_up($a, $b) { return 5; }\n", "the file must start with <?php"},
		"empty":       {"", "the file must start with <?php"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := run(t, newExercise(t, addsUp), tc.code)
			if res.Status != runner.StatusCompileError || !strings.Contains(res.Output, tc.want) {
				t.Errorf("status %s, output %q", res.Status, res.Output)
			}
		})
	}
}

func TestStoppedPrograms(t *testing.T) {
	for name, tc := range map[string]struct{ body, want string }{
		"silent exit":   {`exit;`, "the program exited without results"},
		"exit code":     {`exit(3);`, "the program exited without results: exit status 3"},
		"die":           {`die("giving up");`, "giving up"},
		"out of memory": {`return str_repeat("x", PHP_INT_MAX - 100);`, "Allowed memory size"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := run(t, newExercise(t, addsUp), "<?php\nfunction add_up($a, $b) { "+tc.body+" }\n")
			if res.Status != runner.StatusFailed || len(res.Levels) != 0 || !strings.Contains(res.Output, tc.want) {
				t.Errorf("status %s, output %q, levels %+v", res.Status, res.Output, res.Levels)
			}
		})
	}
}

func TestPrintingAndWarningsAreOutput(t *testing.T) {
	res := run(t, newExercise(t, addsUp), "<?php\nfunction add_up($a, $b) { echo \"debug line\\n\"; $x = $missing; return $a + $b; }\n")
	if res.Status != runner.StatusPassed || !strings.Contains(res.Output, "debug line") {
		t.Errorf("status %s, output %q", res.Status, res.Output)
	}
	if want := "Undefined variable $missing in main.php on line 2"; strings.Count(res.Output, want) != 1 {
		t.Errorf("output %q must show the warning once, without the temp dir", res.Output)
	}
}

func TestTimeout(t *testing.T) {
	r := &Runner{Timeout: time.Second}
	res, err := r.Run(context.Background(), newExercise(t, addsUp), "<?php\nfunction add_up($a, $b) { echo 'looping'; while (true); }\n", 1)
	if err != nil || res.Status != runner.StatusTimeout || res.Output != "looping" {
		t.Errorf("status %s, output %q, error %v", res.Status, res.Output, err)
	}
}

func TestCancelled(t *testing.T) {
	started := filepath.Join(t.TempDir(), "started")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(started); err == nil {
				cancel()
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	code := fmt.Sprintf("<?php\nfunction add_up($a, $b) { touch(%q); sleep(60); }\n", started)
	res, err := (&Runner{Timeout: 2 * time.Minute}).Run(ctx, newExercise(t, addsUp), code, 1)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("result %+v, error %v", res, err)
	}
}

func TestMissingPHPIsError(t *testing.T) {
	r := &Runner{PHPBin: filepath.Join(t.TempDir(), "php")}
	res, err := r.Run(context.Background(), newExercise(t, addsUp), starter, 1)
	if err == nil || !strings.Contains(err.Error(), "php not found") {
		t.Errorf("result %+v, error %v", res, err)
	}
}
