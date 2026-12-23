package runner

import (
	"context"

	"barehand/internal/exercise"
)

const (
	StatusPassed       = "passed"
	StatusFailed       = "failed"
	StatusCompileError = "compile_error"
	StatusTimeout      = "timeout"
)

type CaseResult struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Step   int    `json:"step"`
	Call   string `json:"call,omitempty"`
	Expect string `json:"expect,omitempty"`
	Got    string `json:"got,omitempty"`
	Error  string `json:"error,omitempty"`
}

type LevelResult struct {
	Level  int          `json:"level"`
	Passed bool         `json:"passed"`
	Cases  []CaseResult `json:"cases"`
}

type Result struct {
	Status     string        `json:"status"`
	Output     string        `json:"output"`
	DurationMS int64         `json:"duration_ms"`
	Levels     []LevelResult `json:"levels"`
}

func (r Result) PassedLevels() []int {
	var out []int
	for _, l := range r.Levels {
		if l.Passed {
			out = append(out, l.Level)
		}
	}
	return out
}

type Runner interface {
	Run(ctx context.Context, ex *exercise.Exercise, code string, level int) (Result, error)
}
