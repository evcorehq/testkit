// Command pkgreadme writes a README.md for each package inside a Go module.
//
// Run it in the root folder of the module. It writes the README of every
// package below the root from the package comment, the exported names and the
// first runnable example. It leaves these alone:
//
//   - The README of the module root, which a person writes.
//   - Any other README that a person wrote.
//   - The folders testdata and vendor, hidden folders and nested modules.
//
// # Usage
//
//	go run github.com/evcorehq/testkit/cmd/pkgreadme@latest [-check] [dir]
//
// With -check it writes nothing. It prints each README that is missing or out
// of date, and exits with status 1 if there is one. Use it in CI, so a README
// never differs from the code.
//
// # Exit status
//
//   - 0: every README is up to date.
//   - 1: with -check, a README is missing or out of date.
//   - 2: the module could not be read, or a README could not be written.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/evcorehq/testkit/pkgreadme"
)

// Exit statuses.
const (
	statusPass  = 0
	statusStale = 1
	statusError = 2
)

const (
	firstArgument = 1
	noArguments   = 0
	oneArgument   = 1
	currentDir    = "."
	moduleFile    = "go.mod"
	readmeFile    = "README.md"
	readmeMode    = 0o644
	none          = 0
	one           = 1
)

var (
	errUsage    = errors.New("usage: pkgreadme [-check] [dir]")
	errNoModule = errors.New("go.mod names no module")
)

// moduleLine matches the line of go.mod that names the module.
var moduleLine = regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)`)

// module is the module that the command works on.
type module struct {
	dir   string
	path  string
	check bool
	out   io.Writer
}

func main() {
	os.Exit(run(os.Args[firstArgument:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	mod, err := parseArgs(args, stdout, stderr)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "pkgreadme:", err)

		return statusError
	}

	stale, err := mod.update()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "pkgreadme:", err)

		return statusError
	}

	if mod.check && stale > none {
		_, _ = fmt.Fprintf(
			stderr,
			"pkgreadme: %d README(s) out of date; run pkgreadme\n",
			stale,
		)

		return statusStale
	}

	return statusPass
}

func parseArgs(args []string, stdout, stderr io.Writer) (*module, error) {
	flags := flag.NewFlagSet("pkgreadme", flag.ContinueOnError)
	flags.SetOutput(stderr)

	check := flags.Bool("check", false, "list stale READMEs, write nothing")

	err := flags.Parse(args)
	if err != nil {
		return nil, fmt.Errorf("read arguments: %w", err)
	}

	dir := currentDir

	switch flags.NArg() {
	case noArguments:
	case oneArgument:
		dir = flags.Arg(none)
	default:
		return nil, errUsage
	}

	content, err := os.ReadFile(filepath.Join(dir, moduleFile))
	if err != nil {
		return nil, fmt.Errorf("read module: %w", err)
	}

	match := moduleLine.FindSubmatch(content)
	if match == nil {
		return nil, errNoModule
	}

	return &module{
		dir: dir, path: string(match[one]), check: *check, out: stdout,
	}, nil
}

// update brings the README of each package up to date, or only lists it with
// -check. It returns how many were not.
func (m *module) update() (int, error) {
	stale := none

	err := filepath.WalkDir(
		m.dir,
		func(dir string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.IsDir() || dir == m.dir {
				return err
			}

			changed, err := m.updateFolder(dir, entry.Name())
			stale += changed

			return err
		},
	)
	if err != nil {
		return stale, fmt.Errorf("walk %s: %w", m.dir, err)
	}

	return stale, nil
}

// updateFolder returns how many READMEs of the folder dir, none or one, were
// missing or out of date.
func (m *module) updateFolder(dir, name string) (int, error) {
	if isSkipped(dir, name) {
		return none, filepath.SkipDir
	}

	want, err := m.render(dir)
	if errors.Is(err, pkgreadme.ErrNoPackage) {
		return none, nil
	}

	if err != nil {
		return none, err
	}

	return m.updateFile(filepath.Join(dir, readmeFile), want)
}

// isSkipped reports whether a folder holds no package of the module.
func isSkipped(dir, name string) bool {
	if name == "testdata" || name == "vendor" || name == "node_modules" ||
		strings.HasPrefix(name, currentDir) || strings.HasPrefix(name, "_") {
		return true
	}

	_, err := os.Stat(filepath.Join(dir, moduleFile))

	return err == nil
}

func (m *module) render(dir string) ([]byte, error) {
	relative, err := filepath.Rel(m.dir, dir)
	if err != nil {
		return nil, fmt.Errorf("find package: %w", err)
	}

	readme, err := pkgreadme.Render(pkgreadme.Source{
		Dir:        dir,
		ImportPath: path.Join(m.path, filepath.ToSlash(relative)),
		ModulePath: m.path,
	})
	if err != nil {
		return nil, fmt.Errorf("render README: %w", err)
	}

	return readme, nil
}

func (m *module) updateFile(file string, want []byte) (int, error) {
	//nolint:gosec // the file is in the module that the caller names.
	have, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return none, fmt.Errorf("read README: %w", err)
	}

	isByHand := err == nil && !pkgreadme.IsGenerated(have)
	if isByHand || bytes.Equal(have, want) {
		return none, nil
	}

	_, _ = fmt.Fprintln(m.out, file)

	if m.check {
		return one, nil
	}

	err = os.WriteFile(file, want, readmeMode)
	if err != nil {
		return one, fmt.Errorf("write README: %w", err)
	}

	return one, nil
}
