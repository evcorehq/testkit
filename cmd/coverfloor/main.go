// Command coverfloor fails when a Go package is below its coverage floor.
// It reads go test -cover output from a file, or from standard input when
// the file is "-" or missing.
//
// Usage:
//
//	go test -cover ./... | tee test.txt
//	go run github.com/evcorehq/testkit/cmd/coverfloor@latest -floor 90 test.txt
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/evcorehq/testkit/coverfloor"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("coverfloor", flag.ContinueOnError)
	flags.SetOutput(stderr)

	floor := flags.Float64("floor", 90, "minimum statement coverage of a package, in percent")
	commandFloor := flags.Float64("cmd-floor", 50, "minimum statement coverage of a package under cmd/, in percent")
	skip := flags.String("skip", "", "regular expression of import paths held to no floor")

	if err := flags.Parse(args); err != nil {
		return 2
	}

	floors := coverfloor.Floors{Package: *floor, Command: *commandFloor}

	if *skip != "" {
		pattern, err := regexp.Compile(*skip)
		if err != nil {
			fmt.Fprintln(stderr, "coverfloor: -skip:", err)

			return 2
		}

		floors.Skip = pattern
	}

	input := stdin

	if name := flags.Arg(0); name != "" && name != "-" {
		file, err := os.Open(name)
		if err != nil {
			fmt.Fprintln(stderr, "coverfloor:", err)

			return 2
		}
		defer file.Close()

		input = file
	}

	results, err := coverfloor.Parse(input)
	if err != nil {
		fmt.Fprintln(stderr, "coverfloor:", err)

		return 2
	}

	shortfalls := coverfloor.Check(results, floors)
	for _, shortfall := range shortfalls {
		fmt.Fprintln(stdout, shortfall)
	}

	if len(shortfalls) > 0 {
		fmt.Fprintf(stderr, "coverfloor: %d package(s) below the floor\n", len(shortfalls))

		return 1
	}

	fmt.Fprintf(stdout, "coverfloor: %d package(s) at or above the floor\n", len(results))

	return 0
}
