package golang

import (
	"bytes"
	"context"
	_ "embed"
	"os"
	"path/filepath"
	"text/template"

	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/runner/cases"
	"barehand/internal/runner/proc"
)

//go:embed harness.go.tmpl
var harnessSource string

var harnessTemplate = template.Must(template.New("harness").Parse(harnessSource))

func (r *Runner) runCases(ctx context.Context, dir string, ex *exercise.Exercise, code string, level int) (runner.Result, error) {
	data, err := newHarnessData(ex, code)
	if err != nil {
		return runner.Result{}, err
	}
	var harness bytes.Buffer
	if err := harnessTemplate.Execute(&harness, data); err != nil {
		return runner.Result{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(code), 0o644); err != nil {
		return runner.Result{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, "zz_harness.go"), harness.Bytes(), 0o644); err != nil {
		return runner.Result{}, err
	}
	set, err := cases.Prepare(ex, level)
	if err != nil {
		return runner.Result{}, err
	}
	stdin, err := set.Input()
	if err != nil {
		return runner.Result{}, err
	}

	build := command(ctx, dir, nil, nil, proc.MaxOutput, r.goBin(), "build", "-o", "prog", ".")
	if build.TimedOut {
		return runner.Result{Status: runner.StatusTimeout, Output: build.Shown()}, nil
	}
	if err := build.StartError(); err != nil {
		return runner.Result{}, err
	}
	if build.Err != nil {
		return runner.Result{Status: runner.StatusCompileError, Output: build.Shown()}, nil
	}
	outPath := filepath.Join(dir, "out.json")
	return set.Result(command(ctx, dir, []string{"BAREHAND_OUT=" + outPath}, stdin, proc.MaxOutput, filepath.Join(dir, "prog")), outPath)
}
