// Package testlevels checks that each Go test file belongs to exactly one
// test level, as the EVCore testing policy defines them.
//
// The level of a file comes from its name:
//
//	*_test.go              unit
//	*_functional_test.go   functional
//	*_integration_test.go  integration
//	*_e2e_test.go          end-to-end
//	testmain_test.go       shared (no level)
//
// [Check] reports a file whose build constraint does not select it for its
// level alone, a unit or functional file that imports testdb, and a unit
// file that depends on anything outside pure code.
package testlevels

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

// Level is the test level of a file.
type Level string

// The test levels.
const (
	Unit        Level = "unit"
	Functional  Level = "functional"
	Integration Level = "integration"
	EndToEnd    Level = "e2e"
	Shared      Level = "shared"
)

// TestdbImport is the import path of the integration database helper.
const TestdbImport = "github.com/evcorehq/testkit/testdb"

// ErrNotTestFile is returned by [LevelOf] for a file that is not a Go test file.
var ErrNotTestFile = errors.New("not a Go test file")

// unitForbiddenImports are the packages a unit test must not import: each
// one reaches the network, the process, the disk or a database.
var unitForbiddenImports = map[string]bool{
	"net":                            true,
	"net/http/httptest":              true,
	"os":                             true,
	"os/exec":                        true,
	"io/fs":                          true,
	"path/filepath":                  true,
	"embed":                          true,
	"database/sql":                   true,
	"github.com/jackc/pgx/v5":        true,
	"github.com/jackc/pgx/v5/stdlib": true,
}

// unitForbiddenCalls are the testing.T methods a unit test must not call.
var unitForbiddenCalls = map[string]bool{
	"Setenv":  true,
	"TempDir": true,
	"Chdir":   true,
	// go/parser reads a directory from disk.
	"ParseDir": true,
}

// LevelOf returns the level a test file declares by its name.
func LevelOf(path string) (Level, error) {
	name := filepath.Base(path)
	switch {
	case !strings.HasSuffix(name, "_test.go"):
		return "", fmt.Errorf("%s: %w", path, ErrNotTestFile)
	case name == "testmain_test.go":
		return Shared, nil
	case strings.HasSuffix(name, "_functional_test.go"):
		return Functional, nil
	case strings.HasSuffix(name, "_integration_test.go"):
		return Integration, nil
	case strings.HasSuffix(name, "_e2e_test.go"):
		return EndToEnd, nil
	default:
		return Unit, nil
	}
}

// selection lists, for each level, whether a file of that level must build
// under each -tags value ("" is a plain go test run). End-to-end files live
// in their own packages, so the other levels need not exclude the e2e tag.
var selection = map[Level]map[string]bool{
	Unit:        {"": true, "unit": true, "functional": false, "integration": false},
	Functional:  {"": true, "unit": false, "functional": true, "integration": false},
	Integration: {"": true, "unit": false, "functional": false, "integration": true},
	EndToEnd:    {"": false, "unit": false, "functional": false, "integration": false, "e2e": true},
	Shared:      {"": true, "unit": true, "functional": true, "integration": true},
}

// Check parses one test file and returns every rule it breaks. The source
// may be nil, in which case the file is read from path.
func Check(path string, source []byte) ([]string, error) {
	level, err := LevelOf(path)
	if err != nil {
		return nil, err
	}

	fset := token.NewFileSet()

	var src any
	if source != nil {
		src = source
	}

	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	var problems []string

	expr := buildConstraint(file)
	for tag, want := range selection[level] {
		if got := builds(expr, tag); got != want {
			problems = append(problems, constraintProblem(level, tag, want))
		}
	}

	problems = append(problems, importProblems(level, file)...)

	if level == Unit {
		problems = append(problems, unitBodyProblems(fset, file)...)
	}

	for index := range problems {
		problems[index] = path + ": " + problems[index]
	}

	return sortedUnique(problems), nil
}

func buildConstraint(file *ast.File) constraint.Expr {
	for _, group := range file.Comments {
		if group.Pos() >= file.Package {
			break
		}

		for _, comment := range group.List {
			if !constraint.IsGoBuild(comment.Text) {
				continue
			}

			expr, err := constraint.Parse(comment.Text)
			if err == nil {
				return expr
			}
		}
	}

	return nil
}

// builds reports whether a file with expr builds under go test -tags=tag on
// linux/amd64. Every other platform tag is false.
func builds(expr constraint.Expr, tag string) bool {
	if expr == nil {
		return true
	}

	return expr.Eval(func(name string) bool {
		return name == tag || name == "linux" || name == "amd64" || name == "unix" ||
			strings.HasPrefix(name, "go1.") || name == "gc"
	})
}

func constraintProblem(level Level, tag string, want bool) string {
	run := "plain go test"
	if tag != "" {
		run = "go test -tags=" + tag
	}

	if want {
		return fmt.Sprintf("%s test file is left out of %s; fix its //go:build line", level, run)
	}

	return fmt.Sprintf("%s test file is built by %s; fix its //go:build line", level, run)
}

func importProblems(level Level, file *ast.File) []string {
	var problems []string

	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}

		if path == TestdbImport && (level == Unit || level == Functional) {
			problems = append(problems, fmt.Sprintf("%s test file imports testdb; move it to *_integration_test.go", level))
		}

		if level == Unit && unitForbiddenImports[path] {
			problems = append(problems, fmt.Sprintf("unit test file imports %q; move it to *_functional_test.go", path))
		}
	}

	return problems
}

func unitBodyProblems(fset *token.FileSet, file *ast.File) []string {
	var problems []string

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			if node.Recv != nil {
				problems = append(problems, fmt.Sprintf(
					"line %d: unit test file declares method %s (a test double); move it to *_functional_test.go",
					fset.Position(node.Pos()).Line, node.Name.Name))
			}
		case *ast.CallExpr:
			selector, ok := node.Fun.(*ast.SelectorExpr)
			if ok && unitForbiddenCalls[selector.Sel.Name] {
				problems = append(problems, fmt.Sprintf(
					"line %d: unit test calls %s; move it to *_functional_test.go",
					fset.Position(node.Pos()).Line, selector.Sel.Name))
			}
		}

		return true
	})

	return problems
}

func sortedUnique(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := items[:0]

	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}

	// Stable order for readable output.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}

	return out
}
