// Command coverfloor fails when a Go package is below its coverage floor.
// It reads go test -cover output from a file, or from standard input when
// the file is "-" or missing.
//
// Usage:
//
//	go test -cover ./... | tee test.txt
//	go run github.com/evcorehq/testkit/cmd/coverfloor@latest \
//		-floor 90 test.txt
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/evcorehq/testkit/coverfloor"
)

// Exit statuses.
const (
	statusPass  = 0
	statusBelow = 1
	statusError = 2
)

// Default floors of the EVCore testing policy, in percent.
const (
	defaultFloor        = 90
	defaultCommandFloor = 50
)

const stdinName = "-"

// Positions in the command line.
const (
	firstArgument = 1
	fileArgument  = 0
)

func main() {
	os.Exit(run(os.Args[firstArgument:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	floors, name, err := parseFlags(args, stderr)
	if err != nil {
		return statusError
	}

	results, err := readResults(name, stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "coverfloor:", err)

		return statusError
	}

	shortfalls := coverfloor.Check(results, floors)
	for _, shortfall := range shortfalls {
		_, _ = fmt.Fprintln(stdout, shortfall)
	}

	if shortfalls != nil {
		_, _ = fmt.Fprintf(
			stderr,
			"coverfloor: %d package(s) below the floor\n",
			len(shortfalls),
		)

		return statusBelow
	}

	_, _ = fmt.Fprintf(
		stdout,
		"coverfloor: %d package(s) at or above the floor\n",
		len(results),
	)

	return statusPass
}

// parseFlags reads the command line. It returns the floors and the name of
// the input file. It prints its own errors to stderr.
func parseFlags(
	args []string,
	stderr io.Writer,
) (coverfloor.Floors, string, error) {
	flags := flag.NewFlagSet("coverfloor", flag.ContinueOnError)
	flags.SetOutput(stderr)

	floor := flags.Float64(
		"floor",
		defaultFloor,
		"minimum statement coverage of a package, in percent",
	)
	commandFloor := flags.Float64(
		"cmd-floor",
		defaultCommandFloor,
		"minimum statement coverage of a package under cmd/, in percent",
	)
	skip := flags.String(
		"skip",
		"",
		"regular expression of import paths held to no floor",
	)

	err := flags.Parse(args)
	if err != nil {
		return coverfloor.Floors{}, "", fmt.Errorf("parse flags: %w", err)
	}

	floors := coverfloor.Floors{
		Package: *floor,
		Command: *commandFloor,
		Skip:    nil,
	}

	if *skip != "" {
		pattern, err := regexp.Compile(*skip)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "coverfloor: -skip:", err)

			return coverfloor.Floors{}, "", fmt.Errorf("-skip: %w", err)
		}

		floors.Skip = pattern
	}

	return floors, flags.Arg(fileArgument), nil
}

// readResults parses the go test output in the named file, or in stdin
// when the name is empty or "-".
func readResults(name string, stdin io.Reader) ([]coverfloor.Result, error) {
	if name == "" || name == stdinName {
		return parse(stdin)
	}

	file, err := os.Open(name) //nolint:gosec // the caller names the file.
	if err != nil {
		return nil, fmt.Errorf("open go test output: %w", err)
	}

	results, err := parse(file)

	return results, errors.Join(err, file.Close())
}

func parse(input io.Reader) ([]coverfloor.Result, error) {
	results, err := coverfloor.Parse(input)
	if err != nil {
		return nil, fmt.Errorf("parse go test output: %w", err)
	}

	return results, nil
}
