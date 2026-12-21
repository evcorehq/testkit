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

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(dirs []string, stdout, stderr io.Writer) int {
	if len(dirs) == 0 {
		dirs = []string{"."}
	}

	found := 0

	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if entry.IsDir() {
				name := entry.Name()
				if path != dir && (name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".")) {
					return filepath.SkipDir
				}

				return nil
			}

			if !strings.HasSuffix(path, "_test.go") {
				return nil
			}

			problems, err := testlevels.Check(path, nil)
			if err != nil {
				return err
			}

			for _, problem := range problems {
				fmt.Fprintln(stdout, problem)
			}

			found += len(problems)

			return nil
		})
		if err != nil {
			fmt.Fprintln(stderr, "testlevels:", err)

			return 2
		}
	}

	if found > 0 {
		fmt.Fprintf(stderr, "testlevels: %d problem(s)\n", found)

		return 1
	}

	return 0
}
