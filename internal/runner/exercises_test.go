package runner_test

import (
	"context"
	"testing"
	"time"

	"barehand/internal/exercise"
	"barehand/internal/runner"
	"barehand/internal/runner/golang"
	"barehand/internal/runner/phplang"
)

const (
	exercisesDir = "../../exercises"
	patience     = 2 * time.Minute
)

func TestExercises(t *testing.T) {
	exs, err := exercise.LoadAll(exercisesDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(exs) == 0 {
		t.Fatal("no exercises found")
	}
	runners := runner.ByLanguage{"go": &golang.Runner{Timeout: patience}, "php": &phplang.Runner{Timeout: patience}}
	for _, e := range exs {
		for _, lang := range e.Meta.Languages {
			t.Run(e.Slug+"/"+lang, func(t *testing.T) {
				t.Parallel()
				r, err := runners.For(lang)
				if err != nil {
					t.Fatal(err)
				}
				solution, err := e.Solution(lang)
				if err != nil {
					t.Fatal(err)
				}
				res, err := r.Run(context.Background(), e, solution, e.Meta.Levels)
				if err != nil {
					t.Fatal(err)
				}
				if res.Status != runner.StatusPassed {
					t.Errorf("solution: %s\n%s\n%+v", res.Status, res.Output, res.Levels)
				}
				starter, err := e.Starter(lang)
				if err != nil {
					t.Fatal(err)
				}
				res, err = r.Run(context.Background(), e, starter, e.Meta.Levels)
				if err != nil {
					t.Fatal(err)
				}
				if res.Status == runner.StatusPassed || res.Status == runner.StatusCompileError {
					t.Errorf("starter must compile and fail, got %s\n%s", res.Status, res.Output)
				}
			})
		}
	}
}
