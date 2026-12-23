package cases

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"barehand/internal/check"
	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/runner/proc"
)

const maxShown = 2000

type outcome struct {
	Results []json.RawMessage `json:"results"`
	Error   string            `json:"error"`
}

type flatCase struct {
	level int
	c     exercise.Case
	calls [][]json.RawMessage
}

type Set struct {
	cases []flatCase
	level int
}

func Prepare(ex *exercise.Exercise, level int) (Set, error) {
	cases, err := flatten(ex, level)
	return Set{cases: cases, level: level}, err
}

func (s Set) Input() ([]byte, error) {
	input := make([]map[string]any, len(s.cases))
	for i, fc := range s.cases {
		input[i] = map[string]any{"steps": fc.calls}
	}
	return json.Marshal(input)
}

// Result grades what a harness wrote to outPath.
func (s Set) Result(prog proc.Result, outPath string) (runner.Result, error) {
	res := runner.Result{Output: prog.Shown()}
	if prog.TimedOut {
		res.Status = runner.StatusTimeout
		return res, nil
	}
	if err := prog.StartError(); err != nil {
		return runner.Result{}, err
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		res.Status = runner.StatusFailed
		if res.Output == "" {
			res.Output = "the program exited without results"
			if prog.Err != nil {
				res.Output += ": " + prog.Err.Error()
			}
		}
		return res, nil
	}
	var outcomes []outcome
	if err := json.Unmarshal(raw, &outcomes); err != nil || len(outcomes) != len(s.cases) {
		return runner.Result{}, fmt.Errorf("harness output unreadable: %v", err)
	}
	res.Levels = grade(s.cases, outcomes, s.level)
	res.Status = runner.StatusPassed
	for _, l := range res.Levels {
		if !l.Passed {
			res.Status = runner.StatusFailed
		}
	}
	return res, nil
}

// Key is how step names match function and method names.
func Key(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, "_", ""))
}

func flatten(ex *exercise.Exercise, level int) ([]flatCase, error) {
	var out []flatCase
	for _, l := range ex.Levels[:level] {
		for _, c := range l.Cases {
			fc := flatCase{level: l.Level, c: c}
			for _, step := range c.Steps {
				call := make([]json.RawMessage, len(step.Call))
				for i, arg := range step.Call {
					resolved, err := ex.ResolveArg(arg)
					if err != nil {
						return nil, err
					}
					call[i] = resolved
				}
				fc.calls = append(fc.calls, call)
			}
			out = append(out, fc)
		}
	}
	return out, nil
}

func grade(cases []flatCase, outcomes []outcome, level int) []runner.LevelResult {
	levels := make([]runner.LevelResult, level)
	for i := range levels {
		levels[i] = runner.LevelResult{Level: i + 1, Passed: true}
	}
	for i, fc := range cases {
		cr := gradeCase(fc, outcomes[i])
		lr := &levels[fc.level-1]
		lr.Cases = append(lr.Cases, cr)
		if !cr.Passed {
			lr.Passed = false
		}
	}
	return levels
}

func gradeCase(fc flatCase, o outcome) runner.CaseResult {
	for s, step := range fc.c.Steps {
		cr := runner.CaseResult{Name: fc.c.Name, Step: s, Call: shown(compactCall(step.Call)), Expect: shown(compact(step.Expect))}
		if s >= len(o.Results) {
			cr.Error = o.Error
			if cr.Error == "" {
				cr.Error = "no result for this step"
			}
			return cr
		}
		got := o.Results[s]
		cr.Got = shown(compact(got))
		ok, reason := check.Equal(step.Expect, got)
		if !ok {
			cr.Error = reason
			return cr
		}
	}
	return runner.CaseResult{Name: fc.c.Name, Passed: true, Step: len(fc.c.Steps) - 1}
}

func compact(b json.RawMessage) string {
	var buf bytes.Buffer
	if err := json.Compact(&buf, b); err != nil {
		return string(b)
	}
	return buf.String()
}

func compactCall(call []json.RawMessage) string {
	b, _ := json.Marshal(call)
	return compact(b)
}

func shown(s string) string {
	if len(s) > maxShown {
		return s[:maxShown] + "…"
	}
	return s
}
