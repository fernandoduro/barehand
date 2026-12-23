package phplang

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/runner/cases"
	"barehand/internal/runner/proc"
)

//go:embed harness.php
var harness []byte

const openTag = "<?php"

// Set here so a php.ini cannot hide errors or print them twice.
var settings = []string{"-d", "display_errors=1", "-d", "log_errors=0", "-d", "html_errors=0", "-d", "error_reporting=-1"}

var signature = regexp.MustCompile(`(?mi)^function\s+(\w+)\s*\([^{]*`)

type Runner struct {
	Timeout time.Duration
	PHPBin  string
}

type harnessInput struct {
	Cases      json.RawMessage   `json:"cases"`
	Functions  map[string]string `json:"functions"`
	Signatures map[string]string `json:"signatures"`
}

func (r *Runner) Run(ctx context.Context, ex *exercise.Exercise, code string, level int) (runner.Result, error) {
	return runner.InTempDir(ctx, r.Timeout, ex, level, func(ctx context.Context, dir string) (runner.Result, error) {
		start := time.Now()
		res, err := r.runIn(ctx, dir, ex, code, level)
		// PHP names files by full path, and this directory is gone once the run ends.
		res.Output = strings.ReplaceAll(res.Output, dir+string(filepath.Separator), "")
		res.DurationMS = time.Since(start).Milliseconds()
		return res, err
	})
}

func (r *Runner) runIn(ctx context.Context, dir string, ex *exercise.Exercise, code string, level int) (runner.Result, error) {
	if !strings.HasPrefix(strings.TrimSpace(code), openTag) {
		return runner.Result{Status: runner.StatusCompileError, Output: "the file must start with " + openTag}, nil
	}
	set, err := cases.Prepare(ex, level)
	if err != nil {
		return runner.Result{}, err
	}
	stdin, err := input(ex, set)
	if err != nil {
		return runner.Result{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, "main.php"), []byte(code), 0o644); err != nil {
		return runner.Result{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, "harness.php"), harness, 0o644); err != nil {
		return runner.Result{}, err
	}
	lint := r.php(ctx, dir, nil, nil, "-l", "main.php")
	if lint.TimedOut {
		return runner.Result{Status: runner.StatusTimeout, Output: lint.Shown()}, nil
	}
	if err := lint.StartError(); err != nil {
		return runner.Result{}, fmt.Errorf("php not found: %w", err)
	}
	if lint.Err != nil {
		return runner.Result{Status: runner.StatusCompileError, Output: lint.Shown()}, nil
	}
	outPath := filepath.Join(dir, "out.json")
	return set.Result(r.php(ctx, dir, []string{"BAREHAND_OUT=" + outPath}, stdin, "harness.php"), outPath)
}

func (r *Runner) php(ctx context.Context, dir string, env []string, stdin []byte, args ...string) proc.Result {
	bin := r.PHPBin
	if bin == "" {
		bin = "php"
	}
	return proc.Run(ctx, proc.Command{Dir: dir, Env: env, Stdin: stdin, Limit: proc.MaxOutput, Path: bin, Args: append(settings[:len(settings):len(settings)], args...)})
}

func input(ex *exercise.Exercise, set cases.Set) ([]byte, error) {
	steps, err := set.Input()
	if err != nil {
		return nil, err
	}
	starter, err := ex.Starter("php")
	if err != nil {
		return nil, err
	}
	in := harnessInput{Cases: steps, Functions: map[string]string{}, Signatures: map[string]string{}}
	for _, name := range ex.Meta.Functions {
		in.Functions[cases.Key(name)] = name
	}
	for _, m := range signature.FindAllStringSubmatch(starter, -1) {
		in.Signatures[cases.Key(m[1])] = strings.TrimSpace(m[0])
	}
	return json.Marshal(in)
}
