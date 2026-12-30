// Command testlevels checks every Go test file under the given directories
// (default ".") against the EVCore test levels. It prints one line per
// problem and exits with status 1 when it finds any.
//
// Usage:
//
//	go run github.com/evcorehq/testkit/cmd/testlevels@latest [dir ...]
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/evcorehq/testkit/testlevels"
)

// Exit statuses.
const (
	statusPass     = 0
	statusProblems = 1
	statusError    = 2
)

const (
	firstArgument = 1
	currentDir    = "."
	testSuffix    = "_test.go"
	none          = 0
)

func main() {
	os.Exit(run(os.Args[firstArgument:], os.Stdout, os.Stderr))
}

func run(dirs []string, stdout, stderr io.Writer) int {
	if len(dirs) == none {
		dirs = []string{currentDir}
	}

	found := none

	for _, dir := range dirs {
		count, err := checkDir(dir, stdout)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "testlevels:", err)

			return statusError
		}

		found += count
	}

	if found > none {
		_, _ = fmt.Fprintf(stderr, "testlevels: %d problem(s)\n", found)

		return statusProblems
	}

	return statusPass
}

// checkDir checks every test file under dir, prints each problem to stdout
// and returns how many it found.
func checkDir(dir string, stdout io.Writer) (int, error) {
	found := none

	// WalkDir does not follow a root that is a symbolic link.
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return found, fmt.Errorf("read folder: %w", err)
	}

	//nolint:gosec // the caller names the folder to check.
	err = filepath.WalkDir(
		root,
		func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if entry.IsDir() {
				return skipDir(root, path, entry.Name())
			}

			count, err := checkFile(path, stdout)
			found += count

			return err
		},
	)
	if err != nil {
		return found, fmt.Errorf("walk %s: %w", dir, err)
	}

	return found, nil
}

// skipDir returns filepath.SkipDir for a folder below the root that holds
// no checked test files: testdata, vendor and hidden folders.
func skipDir(root, path, name string) error {
	if path == root {
		return nil
	}

	if name == "testdata" || name == "vendor" ||
		strings.HasPrefix(name, currentDir) {
		return filepath.SkipDir
	}

	return nil
}

// checkFile checks one file when it is a test file, prints each problem to
// stdout and returns how many it found.
func checkFile(path string, stdout io.Writer) (int, error) {
	if !strings.HasSuffix(path, testSuffix) {
		return none, nil
	}

	problems, err := testlevels.Check(path, nil)
	if err != nil {
		return none, fmt.Errorf("check: %w", err)
	}

	for _, problem := range problems {
		_, _ = fmt.Fprintln(stdout, problem)
	}

	return len(problems), nil
}
