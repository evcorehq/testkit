//go:build !functional && !integration

package coverfloor_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/evcorehq/testkit/coverfloor"
)

const output = `ok  	example.com/lib	0.01s	coverage: 93.6% of statements
ok  	example.com/lib/low	0.01s	coverage: 71.0% of statements
ok  	example.com/lib/cmd/tool	0.01s	coverage: 55.0% of statements
ok  	example.com/lib/cmd	0.01s	coverage: 40.0% of statements
    	example.com/lib/internal/testutil		coverage: 0.0% of statements
ok  	example.com/lib/empty	0.01s	coverage: [no statements]
--- FAIL: TestX (0.00s)
FAIL	example.com/lib/broken	0.01s	coverage: 12.5% of statements
`

func TestParse(t *testing.T) {
	t.Parallel()

	results, err := coverfloor.Parse(strings.NewReader(output))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	want := []coverfloor.Result{
		{Package: "example.com/lib", Coverage: 93.6},
		{Package: "example.com/lib/low", Coverage: 71.0},
		{Package: "example.com/lib/cmd/tool", Coverage: 55.0},
		{Package: "example.com/lib/cmd", Coverage: 40.0},
		{Package: "example.com/lib/internal/testutil", Coverage: 0},
		{Package: "example.com/lib/broken", Coverage: 12.5},
	}

	if len(results) != len(want) {
		t.Fatalf("Parse = %v; want %v", results, want)
	}

	for index := range want {
		if results[index] != want[index] {
			t.Errorf("result %d = %v; want %v", index, results[index], want[index])
		}
	}
}

func TestParseRejectsOutputWithoutCoverage(t *testing.T) {
	t.Parallel()

	_, err := coverfloor.Parse(strings.NewReader("ok  \texample.com/lib\t0.01s\n"))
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
		Package: 90,
		Command: 50,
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
		if got := shortfalls[index].String(); got != want[index] {
			t.Errorf("shortfall %d = %q; want %q", index, got, want[index])
		}
	}
}

func TestCheckAtFloorPasses(t *testing.T) {
	t.Parallel()

	results := []coverfloor.Result{{Package: "a", Coverage: 90}, {Package: "a/cmd/x", Coverage: 50}}
	if got := coverfloor.Check(results, coverfloor.Floors{Package: 90, Command: 50}); len(got) != 0 {
		t.Fatalf("Check = %v; want none", got)
	}
}
