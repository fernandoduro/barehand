package runner

import (
	"context"
	"fmt"
	"os"
	"time"

	"barehand/internal/exercise"
)

const defaultTimeout = 10 * time.Second

func InTempDir(ctx context.Context, timeout time.Duration, ex *exercise.Exercise, level int, fn func(ctx context.Context, dir string) (Result, error)) (Result, error) {
	if level < 1 || level > ex.Meta.Levels {
		return Result{}, fmt.Errorf("%s has no level %d", ex.Slug, level)
	}
	if timeout == 0 {
		timeout = defaultTimeout
	}
	dir, err := os.MkdirTemp("", "barehand-run-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(dir)
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	res, err := fn(runCtx, dir)
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	return res, err
}
