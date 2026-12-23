# Writing an exercise

An exercise is a directory under `exercises/`:

```
exercises/renewals/
  meta.json
  statement/level-1.md      one file per level
  cases.json                cases mode only
  go/starter.go             one directory per language
  go/solution.go
  php/starter.php
  php/solution.php
```

Write the statement in your own words. Don't add problems from an interview or a paid assessment.

## meta.json

| Field | Meaning |
|---|---|
| `title` | Shown in the catalog |
| `source` | Link to a public problem it is based on, or empty |
| `difficulty` | `easy`, `medium` or `hard` |
| `tags` | Used by the catalog filter |
| `levels` | Number of levels |
| `mode` | `cases` or `native`, see below |
| `functions` | Cases mode: the functions the steps may call |
| `constructor` | Cases mode, Go only: a function without parameters that returns the value whose methods the steps call |
| `languages` | The languages it can be solved in, such as `go` or `php`. The first one is the default |

## Cases mode

The tests are data, so one `cases.json` serves every language. A case is a list of steps, and a step is a call with its expected results:

```json
{"levels": [{"level": 1, "cases": [
  {"name": "adds", "steps": [{"call": ["Add", 2, 3], "expect": [5]}]}
]}]}
```

- Names match without regard to case or underscores: `next_renewal`, `nextRenewal` and `NextRenewal` are the same function.
- `expect` lists every return value: `[]` for none, and more than one for Go functions with several. A Go `error` is `null` or `true`.
- `null` and `[]` are equal. Otherwise values must match exactly, and in PHP the float `7.0` is not the integer `7`.
- With a `constructor`, each case starts with a new value.
- An argument `{"$file": "big.json"}` is read from that file in the exercise's directory.

Go starters use `package main` without a `main` function. PHP exercises use plain functions only.

## Native mode

Go only, for what JSON cannot express, such as interfaces, callbacks or a clock. The tests are in `go/<name>_test.go`. `TestLevel2` belongs to level 2, and any test without a level in its name belongs to level 1.

## Adding a language

1. Add its name and file extension to `extensions` in `internal/exercise/exercise.go`. The name is also the editor's language for syntax colors, so use Monaco's name for it.
2. Write a runner that implements `runner.Runner`. `internal/runner/phplang` is the smallest example: a harness reads the cases from standard input, calls the functions and writes the results as JSON, and Barehand does the grading.
3. Register the runner in `cmd/barehand/main.go` and in `internal/runner/exercises_test.go`.

An exercise made of plain functions in cases mode can then be offered in that language by adding a starter and a solution.

## Check it

    go test ./internal/runner/ -run TestExercises -v

Each solution must pass every level, and each starter must compile and fail. Look for your exercise in the output: a directory without a `meta.json` is skipped. Restart Barehand to load it.
