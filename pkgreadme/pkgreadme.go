// Package pkgreadme writes the README.md of a Go package from its source.
//
// A package that lives inside another one needs a README for the reader who
// arrives on GitHub, but a copy of the package comment goes out of date.
// [Render] builds the README from what the compiler and the tests already
// check: the package comment, the exported names with the first sentence of
// their comments, the fields that a caller fills in, and the first runnable
// example. To improve the README, improve the package comment or the example.
//
// # What the README holds
//
//   - The import path, or the go install line of a command.
//   - The package comment up to its first heading, and links to the headings.
//     A command has no other reference, so its README holds the whole comment.
//   - The first example of the package, with its output.
//   - One table for each exported struct whose name ends in Fields, Config or
//     Options, with the type and the comment of each field.
//   - The exported functions, types, constants and variables. For a file that
//     another tool generated, such as protoc, only its interfaces and
//     functions that have a comment.
//
// # READMEs written by hand
//
// Each README ends with a note that it comes from the source. [IsGenerated]
// looks for that note at the end, so a tool can leave a README that a person
// wrote as it is. The command cmd/pkgreadme does this for every package of a
// module.
package pkgreadme

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// ErrNoPackage is returned by [Render] for a folder without a Go package that
// builds on linux/amd64.
var ErrNoPackage = errors.New("no Go package")

// notice ends every README that Render writes. Only the addresses of its links
// come after it.
const notice = "_This file comes from the Go source: change the package " +
	"comment or the example,\nthen run `make readmes`._"

// noticeAtEnd matches the notice where Render writes it, with any command, so
// a README that only quotes the notice stays as it is. Blank lines that an
// editor added at the end do not count.
var noticeAtEnd = regexp.MustCompile(
	"\n\n_This file comes from the Go source: change the package " +
		"comment or the example,\nthen run `[^`\n]+`\\._\n" +
		`(\n(\[[^\n]+\]: [^\s]+\n)+)?\s*$`,
)

const (
	// referenceSite shows the reference of each package.
	referenceSite = "https://pkg.go.dev"
	// commandName is the package name of a command.
	commandName = "main"
	mainClause  = "package main\n"
	testSuffix  = "_test.go"
	goSuffix    = ".go"
	slash       = "/"
	newline     = "\n"
	// paragraphEnd ends a paragraph and leaves a blank line.
	paragraphEnd = "\n\n"
	none         = 0
	first        = 0
)

// Source names the package that [Render] reads.
type Source struct {
	// Dir is the folder of the package.
	Dir string
	// ImportPath is the import path of the package, for example
	// "github.com/evcorehq/testkit/testdb".
	ImportPath string
	// ModulePath is the path of the module that holds the package, for
	// example "github.com/evcorehq/testkit".
	ModulePath string
}

// Render returns the README.md of the package. It reads the files that build
// on linux/amd64 without build tags, which are the files that pkg.go.dev shows
// first. It returns [ErrNoPackage] if the folder has none, and an error if a
// file does not parse.
func Render(source Source) ([]byte, error) {
	fset := token.NewFileSet()

	files, generated, err := parseDir(fset, source.Dir)
	if err != nil {
		return nil, err
	}

	pkg, err := doc.NewFromFiles(fset, files, source.ImportPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", source.Dir, err)
	}

	page := &page{
		source:    source,
		fset:      fset,
		pkg:       pkg,
		generated: generated,
		links:     make(map[string]string),
		out:       strings.Builder{},
	}

	return page.render(), nil
}

// IsGenerated reports whether [Render] wrote the README.
func IsGenerated(readme []byte) bool {
	return noticeAtEnd.Match(readme)
}

// parseDir parses the files of the package in dir, with its tests, and returns
// the names of the files that another tool generated.
func parseDir(
	fset *token.FileSet,
	dir string,
) ([]*ast.File, map[string]bool, error) {
	names, err := goFiles(dir)
	if err != nil {
		return nil, nil, err
	}

	files := make([]*ast.File, none, len(names))
	generated := make(map[string]bool)

	for _, name := range names {
		file, err := parser.ParseFile(
			fset, filepath.Join(dir, name), nil, parser.ParseComments,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("parse %s: %w", name, err)
		}

		files = append(files, file)
		generated[filepath.Join(dir, name)] = ast.IsGenerated(file)
	}

	return files, generated, nil
}

// goFiles returns the names of the Go files in dir that build on linux/amd64.
// It returns ErrNoPackage if they are all tests.
func goFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read folder: %w", err)
	}

	var names []string

	for _, entry := range entries {
		builds, err := isBuilt(dir, entry)
		if err != nil {
			return nil, err
		}

		if builds {
			names = append(names, entry.Name())
		}
	}

	isPackage := slices.ContainsFunc(names, func(name string) bool {
		return !strings.HasSuffix(name, testSuffix)
	})
	if !isPackage {
		return nil, fmt.Errorf("%s: %w", dir, ErrNoPackage)
	}

	return names, nil
}

// isBuilt reports whether entry is a Go file that builds on linux/amd64.
func isBuilt(dir string, entry os.DirEntry) (bool, error) {
	if entry.IsDir() || !strings.HasSuffix(entry.Name(), goSuffix) {
		return false, nil
	}

	platform := build.Default
	platform.GOOS = "linux"
	platform.GOARCH = "amd64"
	platform.CgoEnabled = true
	platform.BuildTags = nil
	platform.ToolTags = nil

	builds, err := platform.MatchFile(dir, entry.Name())
	if err != nil {
		return false, fmt.Errorf("read build constraint: %w", err)
	}

	return builds, nil
}

// firstExample returns the example that shows the package best: an example of
// the package itself, else of a function, else of a type or a method. An
// example that the tests run goes before one that they only compile.
func firstExample(pkg *doc.Package) *doc.Example {
	examples := slices.Concat(pkg.Examples, functionExamples(pkg.Funcs))

	for _, typ := range pkg.Types {
		examples = append(examples, functionExamples(typ.Funcs)...)
	}

	for _, typ := range pkg.Types {
		examples = append(examples, typ.Examples...)
		examples = append(examples, functionExamples(typ.Methods)...)
	}

	if len(examples) == none {
		return nil
	}

	index := slices.IndexFunc(examples, func(example *doc.Example) bool {
		return example.Output != "" || example.EmptyOutput
	})

	return examples[max(index, first)]
}

func functionExamples(functions []*doc.Func) []*doc.Example {
	var examples []*doc.Example

	for _, function := range functions {
		examples = append(examples, function.Examples...)
	}

	return examples
}
