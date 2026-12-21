//go:build !unit && !integration

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	atOrAbove = "at or above"
	fileMode  = 0o600
)

type runCase struct {
	name   string
	args   []string
	stdin  string
	code   int
	output string
}

func TestRun(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "test.txt")

	err := os.WriteFile(
		file,
		[]byte("ok  \texample.com/a\t0.1s\tcoverage: 80.0% of statements\n"),
		fileMode,
	)
	if err != nil {
		t.Fatal(err)
	}

	cases := []runCase{
		{
			"below floor",
			[]string{file},
			"", statusBelow,
			"example.com/a: coverage 80.0%, floor 90%",
		},
		{
			"lower floor",
			[]string{"-floor", "80", file},
			"", statusPass,
			"1 package(s) " + atOrAbove,
		},
		{
			"skipped",
			[]string{"-skip", "example", file},
			"", statusPass,
			atOrAbove,
		},
		{
			"stdin",
			[]string{stdinName},
			"ok  \tx\t0.1s\tcoverage: 95.0% of statements\n", statusPass,
			atOrAbove,
		},
		{"no coverage", nil, "ok  \tx\t0.1s\n", statusError, ""},
		{
			"missing file",
			[]string{filepath.Join(t.TempDir(), "none")},
			"",
			statusError, "",
		},
		{"bad skip", []string{"-skip", "(", file}, "", statusError, ""},
		{"bad flag", []string{"-nope"}, "", statusError, ""},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			checkRun(t, testCase)
		})
	}
}

func checkRun(t *testing.T, testCase runCase) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	code := run(
		testCase.args,
		strings.NewReader(testCase.stdin),
		&stdout,
		&stderr,
	)
	if code != testCase.code {
		t.Fatalf(
			"run = %d; want %d (stdout %q, stderr %q)",
			code,
			testCase.code,
			stdout.String(),
			stderr.String(),
		)
	}

	if !strings.Contains(stdout.String(), testCase.output) {
		t.Errorf(
			"stdout = %q; want it to contain %q",
			stdout.String(),
			testCase.output,
		)
	}
}
