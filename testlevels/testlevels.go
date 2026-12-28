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
// file that depends on anything outside pure code. The command
// cmd/testlevels runs it on every test file of a module.
package testlevels

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Level is the test level of a file.
type Level string

// The test levels.
const (
	// Unit tests run pure code: no disk, no network, no process.
	Unit Level = "unit"
	// Functional tests run a package with test doubles, files or a local
	// server.
	Functional Level = "functional"
	// Integration tests run on a real PostgreSQL, through testdb.
	Integration Level = "integration"
	// EndToEnd tests run whole programs. A plain go test leaves them out.
	EndToEnd Level = "e2e"
	// Shared is testmain_test.go, which belongs to every level.
	Shared Level = "shared"
)

// TestdbImport is the import path of the integration database helper.
const TestdbImport = "github.com/evcorehq/testkit/testdb"

// ErrNotTestFile is returned by [LevelOf] for a file that is not a Go test
// file.
var ErrNotTestFile = errors.New("not a Go test file")

// Build tags of the test levels, and the platform go test runs on.
const (
	plainRun   = ""
	unitTag    = "unit"
	funcTag    = "functional"
	integTag   = "integration"
	e2eTag     = "e2e"
	osTag      = "linux"
	archTag    = "amd64"
	unixTag    = "unix"
	gcTag      = "gc"
	goVersion  = "go1."
	testSuffix = "_test.go"
	moveToFunc = "move it to *_functional_test.go"
)

// unitForbiddenImport reports whether a unit test must not import path:
// each such package reaches the network, the process, the disk or a
// database.
func unitForbiddenImport(path string) bool {
	switch path {
	case "net", "net/http/httptest", "os", "os/exec", "io/fs",
		"path/filepath", "embed", "database/sql",
		"github.com/jackc/pgx/v5", "github.com/jackc/pgx/v5/stdlib":
		return true
	default:
		return false
	}
}

// unitForbiddenCall reports whether a unit test must not call the method
// or function name. ParseDir is go/parser reading a directory from disk.
func unitForbiddenCall(name string) bool {
	switch name {
	case "Setenv", "TempDir", "Chdir", "ParseDir":
		return true
	default:
		return false
	}
}

// LevelOf returns the level a test file declares by its name.
func LevelOf(path string) (Level, error) {
	name := filepath.Base(path)
	switch {
	case !strings.HasSuffix(name, testSuffix):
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

// selection lists, for a level, whether a file of that level must build
// under each -tags value ("" is a plain go test run). End-to-end files live
// in their own packages, so the other levels need not exclude the e2e tag.
func selection(level Level) map[string]bool {
	switch level {
	case Unit:
		return map[string]bool{
			plainRun: true, unitTag: true, funcTag: false, integTag: false,
		}
	case Functional:
		return map[string]bool{
			plainRun: true, unitTag: false, funcTag: true, integTag: false,
		}
	case Integration:
		return map[string]bool{
			plainRun: true, unitTag: false, funcTag: false, integTag: true,
		}
	case EndToEnd:
		return map[string]bool{
			plainRun: false, unitTag: false, funcTag: false, integTag: false,
			e2eTag: true,
		}
	case Shared:
		return map[string]bool{
			plainRun: true, unitTag: true, funcTag: true, integTag: true,
		}
	default:
		return nil
	}
}

// Check parses one test file and returns every rule it breaks. The source
// may be nil, in which case the file is read from path.
func Check(path string, source []byte) ([]string, error) {
	level, err := LevelOf(path)
	if err != nil {
		return nil, err
	}

	fset := token.NewFileSet()

	file, err := parseFile(fset, path, source)
	if err != nil {
		return nil, err
	}

	problems := constraintProblems(level, buildConstraint(file))
	problems = append(problems, importProblems(level, file)...)

	if level == Unit {
		problems = append(problems, unitBodyProblems(fset, file)...)
	}

	for index := range problems {
		problems[index] = path + ": " + problems[index]
	}

	return sortedUnique(problems), nil
}

// parseFile parses source, or the file at path when source is nil.
func parseFile(
	fset *token.FileSet,
	path string,
	source []byte,
) (*ast.File, error) {
	var src any
	if source != nil {
		src = source
	}

	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	return file, nil
}

func constraintProblems(level Level, expr constraint.Expr) []string {
	var problems []string

	for tag, want := range selection(level) {
		if builds(expr, tag) == want {
			continue
		}

		verb := "is built by"
		if want {
			verb = "is left out of"
		}

		problems = append(problems, constraintProblem(level, tag, verb))
	}

	return problems
}

func buildConstraint(file *ast.File) constraint.Expr {
	for _, group := range file.Comments {
		if group.Pos() >= file.Package {
			break
		}

		expr := groupConstraint(group)
		if expr != nil {
			return expr
		}
	}

	return nil
}

// groupConstraint returns the first valid //go:build line of a comment
// group, or nil.
func groupConstraint(group *ast.CommentGroup) constraint.Expr {
	for _, comment := range group.List {
		if !constraint.IsGoBuild(comment.Text) {
			continue
		}

		expr, err := constraint.Parse(comment.Text)
		if err == nil {
			return expr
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
		return name == tag || name == osTag || name == archTag ||
			name == unixTag || strings.HasPrefix(name, goVersion) ||
			name == gcTag
	})
}

func constraintProblem(level Level, tag, verb string) string {
	run := "plain go test"
	if tag != plainRun {
		run = "go test -tags=" + tag
	}

	return fmt.Sprintf(
		"%s test file %s %s; fix its //go:build line",
		level,
		verb,
		run,
	)
}

func importProblems(level Level, file *ast.File) []string {
	var problems []string

	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}

		problems = append(problems, importProblem(level, path)...)
	}

	return problems
}

func importProblem(level Level, path string) []string {
	var problems []string

	if path == TestdbImport && (level == Unit || level == Functional) {
		problems = append(problems, fmt.Sprintf(
			"%s test file imports testdb; move it to *_integration_test.go",
			level,
		))
	}

	if level == Unit && unitForbiddenImport(path) {
		problems = append(problems, fmt.Sprintf(
			"unit test file imports %q; %s",
			path,
			moveToFunc,
		))
	}

	return problems
}

func unitBodyProblems(fset *token.FileSet, file *ast.File) []string {
	var problems []string

	ast.Inspect(file, func(node ast.Node) bool {
		problem := unitNodeProblem(fset, node)
		if problem != "" {
			problems = append(problems, problem)
		}

		return true
	})

	return problems
}

// unitNodeProblem returns the problem of one node of a unit test file, or
// "" when it has none.
func unitNodeProblem(fset *token.FileSet, node ast.Node) string {
	switch node := node.(type) {
	case *ast.FuncDecl:
		if node.Recv != nil {
			return fmt.Sprintf(
				"line %d: unit test file declares method %s "+
					"(a test double); %s",
				fset.Position(node.Pos()).Line,
				node.Name.Name,
				moveToFunc,
			)
		}
	case *ast.CallExpr:
		selector, ok := node.Fun.(*ast.SelectorExpr)
		if ok && unitForbiddenCall(selector.Sel.Name) {
			return fmt.Sprintf(
				"line %d: unit test calls %s; %s",
				fset.Position(node.Pos()).Line,
				selector.Sel.Name,
				moveToFunc,
			)
		}
	default:
	}

	return ""
}

func sortedUnique(items []string) []string {
	var out []string

	seen := make(map[string]bool, len(items))

	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}

	// Stable order for readable output.
	slices.Sort(out)

	return out
}
