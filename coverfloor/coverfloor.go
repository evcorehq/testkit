// Package coverfloor holds each Go package to a minimum statement coverage,
// as the EVCore testing policy asks.
//
// It reads the output of go test -cover (one line per package) and returns
// every package below its floor. A package under a cmd directory has its
// own, lower floor.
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
	Package  string
	Coverage float64
}

// Shortfall is a package below its floor.
type Shortfall struct {
	Result

	Floor float64
}

func (s Shortfall) String() string {
	return fmt.Sprintf("%s: coverage %.1f%%, floor %.0f%%", s.Package, s.Coverage, s.Floor)
}

// coverageLine matches the package lines of go test -cover, for example
//
//	ok  	example.com/a	0.01s	coverage: 93.6% of statements
//	    	example.com/b		coverage: 0.0% of statements
//	ok  	example.com/c	0.01s	coverage: [no statements]
var coverageLine = regexp.MustCompile(`^(?:ok|FAIL|\s)\s+(\S+)\s.*coverage: (?:([0-9.]+)% of statements|\[no statements\])`)

// Parse reads go test -cover output and returns the coverage of each
// package, in the order they appear. A package with no statements is left
// out.
func Parse(output io.Reader) ([]Result, error) {
	var results []Result

	scanner := bufio.NewScanner(output)
	sawCoverage := false

	for scanner.Scan() {
		match := coverageLine.FindStringSubmatch(scanner.Text())
		if match == nil {
			continue
		}

		sawCoverage = true

		if match[2] == "" {
			continue
		}

		coverage, err := strconv.ParseFloat(match[2], 64)
		if err != nil {
			return nil, fmt.Errorf("coverage of %s: %w", match[1], err)
		}

		results = append(results, Result{Package: match[1], Coverage: coverage})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read go test output: %w", err)
	}

	if !sawCoverage {
		return nil, ErrNoCoverage
	}

	return results, nil
}

// Check returns every result below its floor.
func Check(results []Result, floors Floors) []Shortfall {
	var shortfalls []Shortfall

	for _, result := range results {
		if floors.Skip != nil && floors.Skip.MatchString(result.Package) {
			continue
		}

		floor := floors.Package
		if isCommand(result.Package) {
			floor = floors.Command
		}

		if result.Coverage < floor {
			shortfalls = append(shortfalls, Shortfall{Result: result, Floor: floor})
		}
	}

	return shortfalls
}

func isCommand(importPath string) bool {
	return strings.Contains(importPath+"/", "/cmd/")
}
