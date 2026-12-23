package runner

import (
	"context"
	"strings"
	"testing"

	"barehand/internal/exercise"
)

type noRunner struct{}

func (noRunner) Run(context.Context, *exercise.Exercise, string, int) (Result, error) {
	return Result{}, nil
}

func TestCoversNamesTheMissingRunner(t *testing.T) {
	exs := []*exercise.Exercise{
		{Slug: "first", Meta: exercise.Meta{Languages: []string{"go"}}},
		{Slug: "second", Meta: exercise.Meta{Languages: []string{"go", "php"}}},
	}
	err := ByLanguage{"go": noRunner{}}.Covers(exs)
	if err == nil || !strings.Contains(err.Error(), "second") || !strings.Contains(err.Error(), "php") {
		t.Errorf("err = %v", err)
	}
	if err := (ByLanguage{"go": noRunner{}, "php": noRunner{}}).Covers(exs); err != nil {
		t.Error(err)
	}
}
