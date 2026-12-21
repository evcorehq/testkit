//go:build !functional && !integration

package coverfloor_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/evcorehq/testkit/coverfloor"
)

const (
	output = `ok  	example.com/lib	0.01s	coverage: 93.6% of statements
ok  	example.com/lib/low	0.01s	coverage: 71.0% of statements
ok  	example.com/lib/cmd/tool	0.01s	coverage: 55.0% of statements
ok  	example.com/lib/cmd	0.01s	coverage: 40.0% of statements
    	example.com/lib/internal/testutil		coverage: 0.0% of statements
ok  	example.com/lib/empty	0.01s	coverage: [no statements]
--- FAIL: TestX (0.00s)
FAIL	example.com/lib/broken	0.01s	coverage: 12.5% of statements
`

	libCoverage      = 93.6
	lowCoverage      = 71.0
	toolCoverage     = 55.0
	cmdCoverage      = 40.0
	testutilCoverage = 0.0
	brokenCoverage   = 12.5

	packageFloor = 90
	commandFloor = 50
)

func TestParse(t *testing.T) {
	t.Parallel()

	results, err := coverfloor.Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	want := []coverfloor.Result{
		{Package: "example.com/lib", Coverage: libCoverage},
		{Package: "example.com/lib/low", Coverage: lowCoverage},
		{Package: "example.com/lib/cmd/tool", Coverage: toolCoverage},
		{Package: "example.com/lib/cmd", Coverage: cmdCoverage},
		{
			Package:  "example.com/lib/internal/testutil",
			Coverage: testutilCoverage,
		},
		{Package: "example.com/lib/broken", Coverage: brokenCoverage},
	}

	if len(results) != len(want) {
		t.Fatalf("Parse = %v; want %v", results, want)
	}

	for index := range want {
		if results[index] != want[index] {
			t.Errorf(
				"result %d = %v; want %v",
				index,
				results[index],
				want[index],
			)
		}
	}
}

func TestParseRejectsOutputWithoutCoverage(t *testing.T) {
	t.Parallel()

	_, err := coverfloor.Parse(
		strings.NewReader("ok  \texample.com/lib\t0.01s\n"),
	)
	if !errors.Is(err, coverfloor.ErrNoCoverage) {
		t.Fatalf("Parse error = %v; want ErrNoCoverage", err)
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	results, err := coverfloor.Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	shortfalls := coverfloor.Check(results, coverfloor.Floors{
		Package: packageFloor,
		Command: commandFloor,
		Skip:    regexp.MustCompile(`/internal/testutil$`),
	})

	want := []string{
		"example.com/lib/low: coverage 71.0%, floor 90%",
		"example.com/lib/cmd: coverage 40.0%, floor 50%",
		"example.com/lib/broken: coverage 12.5%, floor 90%",
	}

	if len(shortfalls) != len(want) {
		t.Fatalf("Check = %v; want %v", shortfalls, want)
	}

	for index := range want {
		got := shortfalls[index].String()
		if got != want[index] {
			t.Errorf("shortfall %d = %q; want %q", index, got, want[index])
		}
	}
}

func TestCheckAtFloorPasses(t *testing.T) {
	t.Parallel()

	results := []coverfloor.Result{
		{Package: "a", Coverage: packageFloor},
		{Package: "a/cmd/x", Coverage: commandFloor},
	}

	got := coverfloor.Check(results, coverfloor.Floors{
		Package: packageFloor,
		Command: commandFloor,
		Skip:    nil,
	})
	if got != nil {
		t.Fatalf("Check = %v; want none", got)
	}
}
