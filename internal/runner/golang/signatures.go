package golang

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"slices"

	"barehand/internal/exercise"
	"barehand/internal/runner/cases"
)

type harnessData struct {
	Constructor string
	Functions   []string
	Signatures  map[string]string
}

func newHarnessData(ex *exercise.Exercise, code string) (harnessData, error) {
	starter, err := ex.Starter("go")
	if err != nil {
		return harnessData{}, err
	}
	signatures, err := expectedSignatures(starter, ex.Meta.Functions)
	if err != nil {
		return harnessData{}, fmt.Errorf("%s starter: %w", ex.Slug, err)
	}
	return harnessData{
		Constructor: ex.Meta.Constructor,
		Functions:   declaredFunctions(code, ex.Meta.Functions),
		Signatures:  signatures,
	}, nil
}

func expectedSignatures(starter string, functions []string) (map[string]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "starter.go", starter, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		method := fn.Recv != nil && fn.Name.IsExported()
		listed := fn.Recv == nil && slices.Contains(functions, fn.Name.Name)
		key := cases.Key(fn.Name.Name)
		// A method shadows a function of the same key, as in the harness.
		if !method && (!listed || out[key] != "") {
			continue
		}
		fn.Body, fn.Doc = nil, nil
		var text bytes.Buffer
		if err := printer.Fprint(&text, fset, fn); err != nil {
			return nil, err
		}
		out[key] = text.String()
	}
	return out, nil
}

// Code that does not parse keeps every function, so the build reports the error.
func declaredFunctions(code string, functions []string) []string {
	file, err := parser.ParseFile(token.NewFileSet(), "main.go", code, parser.SkipObjectResolution)
	if err != nil {
		return functions
	}
	declared := topLevelNames(file)
	var out []string
	for _, name := range functions {
		if declared[name] {
			out = append(out, name)
		}
	}
	return out
}

func topLevelNames(file *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				names[d.Name.Name] = true
			}
		case *ast.GenDecl:
			if d.Tok != token.VAR {
				continue
			}
			for _, spec := range d.Specs {
				for _, name := range spec.(*ast.ValueSpec).Names {
					names[name.Name] = true
				}
			}
		}
	}
	return names
}
