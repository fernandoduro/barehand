package golang

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/runner/proc"
)

func load(t *testing.T, name string) *exercise.Exercise {
	t.Helper()
	e, err := exercise.Load(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func file(t *testing.T, e *exercise.Exercise, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(e.Dir, "go", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// patientRunner is for tests that are not about the time limit, so a busy machine cannot fail them.
func patientRunner() *Runner { return &Runner{Timeout: 2 * time.Minute} }

func run(t *testing.T, e *exercise.Exercise, code string, level int) runner.Result {
	t.Helper()
	r := patientRunner()
	res, err := r.Run(context.Background(), e, code, level)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestCasesSolutionPasses(t *testing.T) {
	e := load(t, "kv")
	res := run(t, e, file(t, e, "solution.go"), 1)
	if res.Status != runner.StatusPassed {
		t.Fatalf("status %s, output %s, levels %+v", res.Status, res.Output, res.Levels)
	}
	if len(res.Levels) != 1 || len(res.Levels[0].Cases) != 4 {
		t.Errorf("levels = %+v", res.Levels)
	}
}

func TestCasesStarterFailsWithDetail(t *testing.T) {
	e := load(t, "kv")
	res := run(t, e, file(t, e, "starter.go"), 1)
	if res.Status != runner.StatusFailed {
		t.Fatalf("status %s", res.Status)
	}
	c := res.Levels[0].Cases[0]
	if c.Passed || c.Step != 1 || !strings.Contains(c.Call, "get") || c.Expect != `["1",true]` || c.Got != `["",false]` {
		t.Errorf("first failure = %+v", c)
	}
}

func TestCasesLevelsUpToRequested(t *testing.T) {
	e := load(t, "adder")
	res := run(t, e, file(t, e, "solution.go"), 1)
	if len(res.Levels) != 1 || res.Status != runner.StatusPassed {
		t.Errorf("level 1 run = %+v", res)
	}
	res = run(t, e, file(t, e, "solution.go"), 2)
	if len(res.Levels) != 2 || res.Status != runner.StatusPassed {
		t.Errorf("level 2 run with $file arg = %+v", res)
	}
}

func TestCasesCompileError(t *testing.T) {
	e := load(t, "adder")
	res := run(t, e, "package main\n\nfunc Add(a, b int) int { return a + }\n", 1)
	if res.Status != runner.StatusCompileError || !strings.Contains(res.Output, "main.go") {
		t.Errorf("got %s: %s", res.Status, res.Output)
	}
}

func TestCasesPanicFailsOnlyThatCase(t *testing.T) {
	e := load(t, "kv")
	code := strings.Replace(file(t, e, "solution.go"), "func (d *DB) Keys() []string {",
		"func (d *DB) Keys() []string {\n\tpanic(\"boom\")", 1)
	res := run(t, e, code, 1)
	cases := res.Levels[0].Cases
	if !cases[0].Passed || cases[1].Passed || !strings.Contains(cases[1].Error, "boom") || !cases[2].Passed || !cases[3].Passed {
		t.Errorf("cases = %+v", cases)
	}
}

func TestCasesWrongArity(t *testing.T) {
	e := load(t, "adder")
	res := run(t, e, "package main\n\nfunc Add(a int) int { return a }\n", 1)
	c := res.Levels[0].Cases[0]
	if c.Passed || !strings.Contains(c.Error, "func(int) int") || !strings.Contains(c.Error, "expected func Add(a, b int) int") {
		t.Errorf("case = %+v", c)
	}
}

func TestCasesUserStdoutIsOutput(t *testing.T) {
	e := load(t, "adder")
	res := run(t, e, "package main\n\nimport \"fmt\"\n\nfunc Add(a, b int) int { fmt.Println(\"debug line\"); return a + b }\n", 1)
	if res.Status != runner.StatusPassed || !strings.Contains(res.Output, "debug line") {
		t.Errorf("status %s output %q", res.Status, res.Output)
	}
}

func TestCasesTimeout(t *testing.T) {
	e := load(t, "adder")
	code := `package main

import (
	"fmt"
	"os/exec"
)

func Add(a, b int) int {
	child := exec.Command("sleep", "60")
	if err := child.Start(); err != nil {
		panic(err)
	}
	fmt.Println(child.Process.Pid)
	for {
	}
}
`
	r := &Runner{Timeout: 3 * time.Second}
	res, err := r.Run(context.Background(), e, code, 1)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != runner.StatusTimeout {
		t.Errorf("status %s", res.Status)
	}
	pid, err := strconv.Atoi(res.Output)
	if err != nil {
		t.Fatalf("the program did not report its child, output %q", res.Output)
	}
	for deadline := time.Now().Add(2 * time.Second); alive(pid); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("child %d of the timed out program is still running", pid)
		}
	}
}

func alive(pid int) bool {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	return err == nil && !strings.Contains(string(b), ") Z ")
}

func TestCasesFailedLevelIsNotPassed(t *testing.T) {
	e := load(t, "adder")
	res := run(t, e, "package main\n\nfunc Add(a, b int) int {\n\tif a < 0 {\n\t\treturn 0\n\t}\n\treturn a + b\n}\n", 2)
	if res.Status != runner.StatusFailed || !slices.Equal(res.PassedLevels(), []int{1}) {
		t.Errorf("status %s, passed levels %v", res.Status, res.PassedLevels())
	}
}

func TestCasesMissingGoIsError(t *testing.T) {
	e := load(t, "adder")
	r := patientRunner()
	r.GoBin = filepath.Join(t.TempDir(), "go")
	if res, err := r.Run(context.Background(), e, file(t, e, "solution.go"), 1); err == nil {
		t.Errorf("got result %+v", res)
	}
}

func renamed(t *testing.T, e *exercise.Exercise, from, to string) string {
	t.Helper()
	return strings.Replace(file(t, e, "solution.go"), from, to, 1)
}

func TestCasesMissingMethodNamesExpectedSignature(t *testing.T) {
	e := load(t, "kv")
	res := run(t, e, renamed(t, e, ") Keys()", ") AllKeys()"), 1)
	cases := res.Levels[0].Cases
	if cases[1].Passed || !strings.Contains(cases[1].Error, "func (d *DB) Keys() []string") || !cases[0].Passed || !cases[2].Passed || !cases[3].Passed {
		t.Errorf("cases = %+v", cases)
	}
}

func TestCasesMissingFunctionFailsOnlyItsCases(t *testing.T) {
	e := load(t, "kv")
	res := run(t, e, renamed(t, e, "func Pair(", "func Join("), 1)
	if res.Status != runner.StatusFailed {
		t.Fatalf("status %s: %s", res.Status, res.Output)
	}
	cases := res.Levels[0].Cases
	if cases[3].Passed || !strings.Contains(cases[3].Error, "func Pair(p KV) string") || !cases[0].Passed || !cases[1].Passed || !cases[2].Passed {
		t.Errorf("cases = %+v", cases)
	}
}

func TestCasesFunctionDeclaredAsVar(t *testing.T) {
	e := load(t, "adder")
	res := run(t, e, "package main\n\nvar Add = func(a, b int) int { return a + b }\n", 1)
	if res.Status != runner.StatusPassed {
		t.Errorf("got %+v", res)
	}
}

func fakeGo(t *testing.T, env, build string) *Runner {
	t.Helper()
	path := filepath.Join(t.TempDir(), "go")
	script := "#!/bin/sh\ncase \"$1\" in\nenv) " + env + " ;;\nbuild) " + build + " ;;\nesac\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	r := patientRunner()
	r.GoBin = path
	return r
}

const fakeVersion = "echo go1.26.2"

func cancelledRun(t *testing.T, r *Runner, code, started string) {
	t.Helper()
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
	res, err := r.Run(ctx, load(t, "adder"), code, 1)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("result %+v, error %v", res, err)
	}
}

func TestCasesCancelledDuringBuild(t *testing.T) {
	started := filepath.Join(t.TempDir(), "started")
	cancelledRun(t, fakeGo(t, fakeVersion, "touch '"+started+"'; exec sleep 30"), "package main\n", started)
}

func TestCasesCancelledDuringRun(t *testing.T) {
	started := filepath.Join(t.TempDir(), "started")
	code := fmt.Sprintf(`package main

import (
	"os"
	"time"
)

func Add(a, b int) int {
	os.WriteFile(%q, nil, 0o644)
	time.Sleep(time.Minute)
	return 0
}
`, started)
	cancelledRun(t, patientRunner(), code, started)
}

func TestCasesDeadlineDuringGoEnv(t *testing.T) {
	r := fakeGo(t, "exec sleep 30", "")
	r.Timeout = 200 * time.Millisecond
	res, err := r.Run(context.Background(), load(t, "adder"), "package main\n", 1)
	if err != nil || res.Status != runner.StatusTimeout {
		t.Errorf("status %q, error %v", res.Status, err)
	}
}

func TestCasesUnstartableProcessIsError(t *testing.T) {
	for name, r := range map[string]*Runner{
		"build":   fakeGo(t, `rm "$0"; `+fakeVersion, ""),
		"program": fakeGo(t, fakeVersion, ": > prog"),
	} {
		t.Run(name, func(t *testing.T) {
			if res, err := r.Run(context.Background(), load(t, "adder"), "package main\n", 1); err == nil {
				t.Errorf("got result %+v", res)
			}
		})
	}
}

func TestCasesLeftoverBuildChildIsNotACompileError(t *testing.T) {
	r := fakeGo(t, fakeVersion, `sleep 2 & printf '#!/bin/sh\n' > prog; chmod +x prog`)
	res, err := r.Run(context.Background(), load(t, "adder"), "package main\n", 1)
	if err != nil || res.Status != runner.StatusFailed {
		t.Errorf("status %q, error %v", res.Status, err)
	}
}

func TestCasesLeftoverProgramChildIsNotAnError(t *testing.T) {
	e := load(t, "adder")
	res := run(t, e, `package main

import (
	"os"
	"os/exec"
)

func Add(a, b int) int {
	child := exec.Command("sleep", "2")
	child.Stdout = os.Stdout
	if err := child.Start(); err != nil {
		panic(err)
	}
	return a + b
}
`, 1)
	if res.Status != runner.StatusPassed {
		t.Errorf("got %+v", res)
	}
}

func TestCasesCleanExitWithoutResults(t *testing.T) {
	e := load(t, "adder")
	res := run(t, e, "package main\n\nimport \"os\"\n\nfunc Add(a, b int) int { os.Exit(0); return 0 }\n", 1)
	if res.Status != runner.StatusFailed || res.Output != "the program exited without results" {
		t.Errorf("status %s, output %q", res.Status, res.Output)
	}
}

func TestCasesPrintLoopIsTruncated(t *testing.T) {
	e := load(t, "adder")
	res := run(t, e, "package main\n\nimport \"fmt\"\n\nfunc Add(a, b int) int {\n\tfor range 100000 {\n\t\tfmt.Println(\"spam\")\n\t}\n\treturn a + b\n}\n", 1)
	if res.Status != runner.StatusPassed || !strings.HasSuffix(res.Output, "\n… output truncated") || len(res.Output) > proc.MaxOutput+len(proc.TruncationMarker) {
		t.Errorf("status %s, output of %d bytes", res.Status, len(res.Output))
	}
}

func TestNativeSolutionPasses(t *testing.T) {
	e := load(t, "levels")
	res := run(t, e, file(t, e, "solution.go"), 2)
	if res.Status != runner.StatusPassed || !slices.Equal(res.PassedLevels(), []int{1, 2}) {
		t.Fatalf("got %+v", res)
	}
	if len(res.Levels[0].Cases) != 2 || len(res.Levels[1].Cases) != 1 {
		t.Errorf("level 1 should hold TestLevel1 and TestHelperIsLevelOne, level 2 TestLevel2: %+v", res.Levels)
	}
}

func TestNativeRunsOnlyRequestedLevels(t *testing.T) {
	e := load(t, "levels")
	code := strings.Replace(file(t, e, "starter.go"), "return 0", "return 2 * n", 1)
	res := run(t, e, code, 1)
	if res.Status != runner.StatusPassed || len(res.Levels) != 1 {
		t.Errorf("level 1 run = %+v", res)
	}
}

func TestNativeFailureCarriesTestOutput(t *testing.T) {
	e := load(t, "levels")
	res := run(t, e, file(t, e, "starter.go"), 1)
	if res.Status != runner.StatusFailed {
		t.Fatalf("status %s", res.Status)
	}
	var failed runner.CaseResult
	for _, c := range res.Levels[0].Cases {
		if !c.Passed {
			failed = c
		}
	}
	if failed.Name != "TestLevel1" || !strings.Contains(failed.Error, "Double(2) = 0") {
		t.Errorf("failed case = %+v", failed)
	}
}

func TestNativeCompileError(t *testing.T) {
	e := load(t, "levels")
	res := run(t, e, "package levels\n\nfunc Double(n int) int { return }\n", 1)
	if res.Status != runner.StatusCompileError || !strings.Contains(res.Output, "levels.go") {
		t.Errorf("status %s: %s", res.Status, res.Output)
	}
}

func doubling(t *testing.T, e *exercise.Exercise, imports, body string) string {
	t.Helper()
	code := renamed(t, e, "func Double(n int) int { return 2 * n }", "func Double(n int) int {\n"+body+"\n}")
	return strings.Replace(code, "package levels\n", "package levels\n\n"+imports+"\n", 1)
}

func caseErrors(res runner.Result) map[string]string {
	out := map[string]string{}
	for _, l := range res.Levels {
		for _, c := range l.Cases {
			if !c.Passed {
				out[c.Name] = c.Error
			}
		}
	}
	return out
}

func TestNativePanicPassesNoLevel(t *testing.T) {
	e := load(t, "levels")
	res := run(t, e, doubling(t, e, "", `panic("boom in double")`), 2)
	if res.Status != runner.StatusFailed || len(res.PassedLevels()) != 0 || len(res.Levels) != 2 {
		t.Fatalf("got %+v", res)
	}
	errs := caseErrors(res)
	if !strings.Contains(errs["TestLevel1"], "panic: boom in double") {
		t.Errorf("TestLevel1 error %q", errs["TestLevel1"])
	}
	for _, name := range []string{"TestLevel2", "TestHelperIsLevelOne"} {
		if errs[name] != "the test did not run" {
			t.Errorf("%s error %q", name, errs[name])
		}
	}
}

func TestNativeExitPassesNoLevel(t *testing.T) {
	want := map[string]string{
		"TestLevel1":           "the test did not finish",
		"TestLevel2":           "the test did not run",
		"TestHelperIsLevelOne": "the test did not run",
	}
	for name, exit := range map[string]struct{ pkg, call string }{
		"success": {"os", "os.Exit(0)"},
		"failure": {"os", "os.Exit(1)"},
		"syscall": {"syscall", "syscall.Exit(0)"},
	} {
		t.Run(name, func(t *testing.T) {
			e := load(t, "levels")
			res := run(t, e, doubling(t, e, `import "`+exit.pkg+`"`, exit.call+"\nreturn 0"), 2)
			if res.Status != runner.StatusFailed || len(res.PassedLevels()) != 0 || len(res.Levels) != 2 {
				t.Fatalf("got %+v", res)
			}
			if errs := caseErrors(res); !maps.Equal(errs, want) {
				t.Errorf("errors %q", errs)
			}
		})
	}
}

func TestNativeUnterminatedPrintKeepsVerdict(t *testing.T) {
	e := load(t, "levels")
	res := run(t, e, doubling(t, e, `import "fmt"`, "fmt.Print(\"no newline\")\nreturn 2 * n"), 2)
	if res.Status != runner.StatusPassed {
		t.Errorf("status %s, errors %q", res.Status, caseErrors(res))
	}
}

func TestNativeLevelWithoutTestsIsNotPassed(t *testing.T) {
	e := load(t, "levels")
	e.Meta.Levels = 3
	res := run(t, e, file(t, e, "solution.go"), 3)
	if res.Status != runner.StatusFailed || !slices.Equal(res.PassedLevels(), []int{1, 2}) {
		t.Errorf("got %+v", res)
	}
}

func TestNativeTimeoutShowsPrintedText(t *testing.T) {
	e := load(t, "levels")
	r := &Runner{Timeout: 3 * time.Second}
	res, err := r.Run(context.Background(), e, doubling(t, e, `import "fmt"`, "fmt.Println(\"looping now\")\nfor {\n}"), 1)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != runner.StatusTimeout || res.Output != "looping now" || len(res.PassedLevels()) != 0 {
		t.Errorf("got %+v", res)
	}
}

func TestNativeEndlessInitTimesOut(t *testing.T) {
	e := load(t, "levels")
	r := &Runner{Timeout: 3 * time.Second}
	res, err := r.Run(context.Background(), e, file(t, e, "solution.go")+"\nfunc init() {\n\tfor {\n\t}\n}\n", 1)
	if err != nil || res.Status != runner.StatusTimeout || len(res.PassedLevels()) != 0 {
		t.Errorf("result %+v, error %v", res, err)
	}
}

func TestNativePanicBeforeTests(t *testing.T) {
	e := load(t, "levels")
	res := run(t, e, file(t, e, "solution.go")+"\nfunc init() { panic(\"boom in init\") }\n", 1)
	if res.Status != runner.StatusFailed || !strings.Contains(res.Output, "boom in init") || len(res.PassedLevels()) != 0 {
		t.Errorf("got %+v", res)
	}
}

func TestNativePrintingDoesNotHideResults(t *testing.T) {
	e := load(t, "levels")
	res := run(t, e, doubling(t, e, `import "fmt"`, "for range 10000 {\nfmt.Println(\"spam\")\n}\nreturn 2 * n"), 2)
	if res.Status != runner.StatusPassed {
		t.Errorf("status %s, errors %.200q", res.Status, caseErrors(res))
	}
}

func TestNativeOversizedStreamIsMarked(t *testing.T) {
	e := load(t, "levels")
	res := run(t, e, doubling(t, e, "import (\n\"fmt\"\n\"strings\"\n)", "fmt.Println(strings.Repeat(\"x\\n\", maxLines))\nreturn 2 * n")+"\nconst maxLines = 200000\n", 1)
	if res.Status != runner.StatusFailed || !strings.HasSuffix(res.Output, proc.TruncationMarker) || len(res.PassedLevels()) != 0 {
		t.Errorf("status %s, output of %d bytes", res.Status, len(res.Output))
	}
}

func TestNativeUnstartableProcessIsError(t *testing.T) {
	r := fakeGo(t, fakeVersion, "")
	script := "#!/bin/sh\ncase \"$1\" in\nenv) " + fakeVersion + " ;;\ntest) rm \"$0\" ;;\nesac\n"
	if err := os.WriteFile(r.GoBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if res, err := r.Run(context.Background(), load(t, "levels"), "package levels\n", 1); err == nil {
		t.Errorf("got result %+v", res)
	}
}

func wrong(t *testing.T, e *exercise.Exercise) string {
	t.Helper()
	code := renamed(t, e, "return 2 * n", "return 0")
	return strings.Replace(code, "return 3 * n", "return 0", 1)
}

func TestNativeUnterminatedInitPrintHidesNoTest(t *testing.T) {
	e := load(t, "levels")
	code := renamed(t, e, "return 2 * n", "return 0")
	code = strings.Replace(code, "package levels\n", "package levels\n\nimport \"fmt\"\n\nfunc init() { fmt.Print(\"ready\") }\n", 1)
	res := run(t, e, code, 2)
	if res.Status != runner.StatusFailed || !slices.Equal(res.PassedLevels(), []int{2}) || !strings.Contains(caseErrors(res)["TestLevel1"], "Double(2) = 0") {
		t.Errorf("got %+v", res)
	}
}

func TestNativeInitFaultsAreResults(t *testing.T) {
	for name, init := range map[string]struct{ pkg, body string }{
		"flood": {"fmt", "for range 5000 {\nfmt.Println(\"init spam\")\n}"},
		"exit":  {"os", "os.Exit(0)"},
	} {
		t.Run(name, func(t *testing.T) {
			e := load(t, "levels")
			code := strings.Replace(wrong(t, e), "package levels\n", "package levels\n\nimport \""+init.pkg+"\"\n\nfunc init() {\n"+init.body+"\n}\n", 1)
			res := run(t, e, code, 2)
			if res.Status != runner.StatusFailed || len(res.PassedLevels()) != 0 {
				t.Errorf("got status %s, passed %v", res.Status, res.PassedLevels())
			}
		})
	}
}

func withTests(t *testing.T, testSrc string) *exercise.Exercise {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "levels")
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "levels"))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go", "levels_test.go"), []byte(testSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	e, err := exercise.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestNativeLevelZeroIsError(t *testing.T) {
	e := withTests(t, "package levels\n\nimport \"testing\"\n\nfunc TestLevel0(t *testing.T) {}\n")
	r := patientRunner()
	if res, err := r.Run(context.Background(), e, file(t, e, "solution.go"), 1); err == nil {
		t.Errorf("got result %+v", res)
	}
}

func TestNativeNoTestsUpToLevelIsError(t *testing.T) {
	e := withTests(t, "package levels\n\nimport \"testing\"\n\nfunc TestLevel2(t *testing.T) {}\n")
	r := patientRunner()
	if res, err := r.Run(context.Background(), e, file(t, e, "solution.go"), 1); err == nil || !strings.Contains(err.Error(), "no tests up to level 1") {
		t.Errorf("result %+v, error %v", res, err)
	}
}

func TestNativeSelectsTestsByGoRules(t *testing.T) {
	e := withTests(t, `package levels

import (
	"os"
	"testing"
)

type suite struct{}

func TestMain(m *testing.M) { os.Exit(m.Run()) }

func TestZ(t *testing.T) {}

func (suite) TestMethod(t *testing.T) {}

func Testify(t *testing.T) {}

func TestTwo(t *testing.T, n int) {}

func TestNoArgs() {}

func Test_under(t *testing.T) {}

func Test(t *testing.T) {}
`)
	// go test refuses to build TestTwo and TestNoArgs, so only the selection is checked.
	got, err := testNames(e.NativeTestPath("go"))
	if err != nil || !slices.Equal(got, []string{"TestZ", "Test_under", "Test"}) {
		t.Errorf("names %q, error %v", got, err)
	}
}

func TestNativeUnfinishedCarriesCause(t *testing.T) {
	for name, fault := range map[string]struct{ imports, body, cause string }{
		"goroutine panic": {`import "time"`, "go func() { panic(\"boom in goroutine\") }()\ntime.Sleep(time.Minute)\nreturn 0", "panic: boom in goroutine"},
		"stack overflow":  {`import "runtime/debug"`, "debug.SetMaxStack(1 << 20)\nvar down func(int) int\ndown = func(i int) int { return down(i+1) + 1 }\nreturn down(n)", "stack overflow"},
	} {
		t.Run(name, func(t *testing.T) {
			e := load(t, "levels")
			res := run(t, e, doubling(t, e, fault.imports, fault.body), 1)
			got := caseErrors(res)["TestLevel1"]
			if !strings.HasPrefix(got, "the test did not finish\n") || !strings.Contains(got, fault.cause) {
				t.Errorf("error %.300q", got)
			}
		})
	}
}

func TestNativeSubtestFailureReachesParent(t *testing.T) {
	e := withTests(t, `package levels

import "testing"

func TestLevel1(t *testing.T) {
	t.Run("two", func(t *testing.T) {
		if got := Double(2); got != 4 {
			t.Errorf("subtest saw %d", got)
		}
	})
}
`)
	res := run(t, e, file(t, e, "starter.go"), 1)
	if got := caseErrors(res)["TestLevel1"]; !strings.Contains(got, "subtest saw 0") || strings.Contains(got, "--- ") {
		t.Errorf("error %q", got)
	}
}

func TestNativeSubtestVerdictIsNotTheParents(t *testing.T) {
	e := withTests(t, `package levels

import (
	"os"
	"testing"
)

func TestLevel1(t *testing.T) {
	t.Run("passes", func(t *testing.T) {})
	os.Exit(0)
}
`)
	res := run(t, e, file(t, e, "solution.go"), 1)
	if got := caseErrors(res)["TestLevel1"]; got != "the test did not finish" {
		t.Errorf("got %+v", res)
	}
}
