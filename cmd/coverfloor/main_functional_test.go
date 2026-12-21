//go:build !unit && !integration

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "test.txt")
	if err := os.WriteFile(file, []byte("ok  \texample.com/a\t0.1s\tcoverage: 80.0% of statements\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		args   []string
		stdin  string
		code   int
		output string
	}{
		{"below floor", []string{file}, "", 1, "example.com/a: coverage 80.0%, floor 90%"},
		{"lower floor", []string{"-floor", "80", file}, "", 0, "1 package(s) at or above"},
		{"skipped", []string{"-skip", "example", file}, "", 0, "at or above"},
		{"stdin", []string{"-"}, "ok  \tx\t0.1s\tcoverage: 95.0% of statements\n", 0, "at or above"},
		{"no coverage", nil, "ok  \tx\t0.1s\n", 2, ""},
		{"missing file", []string{filepath.Join(t.TempDir(), "none")}, "", 2, ""},
		{"bad skip", []string{"-skip", "(", file}, "", 2, ""},
		{"bad flag", []string{"-nope"}, "", 2, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer

			code := run(tc.args, strings.NewReader(tc.stdin), &stdout, &stderr)
			if code != tc.code {
				t.Fatalf("run = %d; want %d (stdout %q, stderr %q)", code, tc.code, stdout.String(), stderr.String())
			}

			if !strings.Contains(stdout.String(), tc.output) {
				t.Errorf("stdout = %q; want it to contain %q", stdout.String(), tc.output)
			}
		})
	}
}
