// Package coverfloor holds each Go package to a minimum statement coverage,
// as the EVCore testing policy asks.
//
// It reads the output of go test -cover (one line per package) and returns
// every package below its floor. A package under a cmd directory has its
// own, lower floor.
//
// [Parse] reads the output into one [Result] for each package. [Check]
// compares the results with the [Floors] and returns a [Shortfall] for each
// package that misses its floor. The command cmd/coverfloor does both, for a
// Makefile or CI.
package coverfloor

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// ErrNoCoverage is returned by [Parse] when the output holds no coverage
// line: go test ran without -cover, or every package failed to build.
var ErrNoCoverage = errors.New("no coverage lines in go test output")

// Floors are the minimum coverage percentages.
type Floors struct {
	// Package is the floor of every package that is not a command.
	Package float64
	// Command is the floor of a package whose import path has a /cmd/
	// element or ends in /cmd.
	Command float64
	// Skip matches import paths held to no floor, such as test helpers.
	// Nil skips nothing.
	Skip *regexp.Regexp
}

// Result is the coverage of one package.
type Result struct {
	// Package is the import path of the package.
	Package string
	// Coverage is the percentage of statements that the tests ran.
	Coverage float64
}

// Shortfall is a package below its floor.
type Shortfall struct {
	Result

	// Floor is the percentage that the package had to reach.
	Floor float64
}

// String returns the package with its coverage and its floor, as one line of
// a report.
func (s Shortfall) String() string {
	return fmt.Sprintf(
		"%s: coverage %.1f%%, floor %.0f%%",
		s.Package,
		s.Coverage,
		s.Floor,
	)
}

// Submatch indexes of coverageLine.
const (
	packageGroup  = 1
	coverageGroup = 2
	floatBits     = 64
	noFloor       = 0.0
)

// coverageLine matches the package lines of go test -cover, for example
//
//	ok  	example.com/a	0.01s	coverage: 93.6% of statements
//	    	example.com/b		coverage: 0.0% of statements
//	ok  	example.com/c	0.01s	coverage: [no statements]
var coverageLine = regexp.MustCompile(
	`^(?:ok|FAIL|\s)\s+(\S+)\s.*coverage: ` +
		`(?:([0-9.]+)% of statements|\[no statements\])`,
)

// Parse reads go test -cover output and returns the coverage of each
// package, in the order they appear. A package with no statements is left
// out.
func Parse(output io.Reader) ([]Result, error) {
	var matches [][]string

	scanner := bufio.NewScanner(output)
	for scanner.Scan() {
		match := coverageLine.FindStringSubmatch(scanner.Text())
		if match != nil {
			matches = append(matches, match)
		}
	}

	err := scanner.Err()
	if err != nil {
		return nil, fmt.Errorf("read go test output: %w", err)
	}

	if matches == nil {
		return nil, ErrNoCoverage
	}

	return toResults(matches)
}

// toResults turns coverageLine matches into results. A match with no
// statements is left out.
func toResults(matches [][]string) ([]Result, error) {
	var results []Result

	for _, match := range matches {
		if match[coverageGroup] == "" {
			continue
		}

		coverage, err := strconv.ParseFloat(match[coverageGroup], floatBits)
		if err != nil {
			return nil, fmt.Errorf(
				"coverage of %s: %w",
				match[packageGroup],
				err,
			)
		}

		results = append(
			results,
			Result{Package: match[packageGroup], Coverage: coverage},
		)
	}

	return results, nil
}

// Check returns every result below its floor.
func Check(results []Result, floors Floors) []Shortfall {
	var shortfalls []Shortfall

	for _, result := range results {
		floor, held := floorOf(result.Package, floors)
		if held && result.Coverage < floor {
			shortfalls = append(
				shortfalls,
				Shortfall{Result: result, Floor: floor},
			)
		}
	}

	return shortfalls
}

// floorOf returns the floor of a package, and false when Skip matches it.
func floorOf(importPath string, floors Floors) (float64, bool) {
	if floors.Skip != nil && floors.Skip.MatchString(importPath) {
		return noFloor, false
	}

	if isCommand(importPath) {
		return floors.Command, true
	}

	return floors.Package, true
}

func isCommand(importPath string) bool {
	return strings.Contains(importPath+"/", "/cmd/")
}
