package golang

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/runner/proc"
)

type Runner struct {
	Timeout time.Duration
	GoBin   string
}

func (r *Runner) Run(ctx context.Context, ex *exercise.Exercise, code string, level int) (runner.Result, error) {
	return runner.InTempDir(ctx, r.Timeout, ex, level, func(ctx context.Context, dir string) (runner.Result, error) {
		return r.runIn(ctx, dir, ex, code, level)
	})
}

func (r *Runner) runIn(ctx context.Context, dir string, ex *exercise.Exercise, code string, level int) (runner.Result, error) {
	if err := r.writeGoMod(ctx, dir); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return runner.Result{Status: runner.StatusTimeout}, nil
		}
		return runner.Result{}, err
	}
	start := time.Now()
	var res runner.Result
	var err error
	switch ex.Meta.Mode {
	case exercise.ModeCases:
		res, err = r.runCases(ctx, dir, ex, code, level)
	case exercise.ModeNative:
		res, err = r.runNative(ctx, dir, ex, code, level)
	default:
		err = fmt.Errorf("unknown mode %q", ex.Meta.Mode)
	}
	res.DurationMS = time.Since(start).Milliseconds()
	return res, err
}

func (r *Runner) goBin() string {
	if r.GoBin != "" {
		return r.GoBin
	}
	return "go"
}

func (r *Runner) writeGoMod(ctx context.Context, dir string) error {
	out, err := exec.CommandContext(ctx, r.goBin(), "env", "GOVERSION").Output()
	if err != nil {
		return fmt.Errorf("go toolchain not found: %w", err)
	}
	version := strings.TrimPrefix(strings.TrimSpace(string(out)), "go")
	if parts := strings.SplitN(version, ".", 3); len(parts) >= 2 {
		version = parts[0] + "." + parts[1]
	}
	return os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module barehand\n\ngo "+version+"\n"), 0o644)
}

func command(ctx context.Context, dir string, env []string, stdin []byte, limit int, path string, args ...string) proc.Result {
	env = append([]string{"GOTOOLCHAIN=local", "GOFLAGS="}, env...)
	return proc.Run(ctx, proc.Command{Dir: dir, Env: env, Stdin: stdin, Limit: limit, Path: path, Args: args})
}
