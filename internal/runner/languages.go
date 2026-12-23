package runner

import (
	"errors"
	"fmt"

	"barehand/internal/exercise"
)

type ByLanguage map[string]Runner

func (b ByLanguage) For(lang string) (Runner, error) {
	r, ok := b[lang]
	if !ok {
		return nil, fmt.Errorf("no runner for %s", lang)
	}
	return r, nil
}

func (b ByLanguage) Covers(exs []*exercise.Exercise) error {
	var errs []error
	for _, e := range exs {
		for _, lang := range e.Meta.Languages {
			if _, err := b.For(lang); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", e.Slug, err))
			}
		}
	}
	return errors.Join(errs...)
}
