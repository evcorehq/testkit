//go:build !unit && !integration

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	clean := t.TempDir()
	writeFile(t, filepath.Join(clean, "a_test.go"), "//go:build !functional && !integration\n\npackage a\n")
	writeFile(t, filepath.Join(clean, "testdata", "b_test.go"), "package broken\n")
	writeFile(t, filepath.Join(clean, ".git", "c_test.go"), "package broken\n")
	writeFile(t, filepath.Join(clean, "a.go"), "package a\n")

	dirty := t.TempDir()
	writeFile(t, filepath.Join(dirty, "a_test.go"), "package a\n")

	invalid := t.TempDir()
	writeFile(t, filepath.Join(invalid, "a_test.go"), "package\n")

	cases := []struct {
		name   string
		args   []string
		code   int
		output string
	}{
		{"clean", []string{clean}, 0, ""},
		{"problems", []string{dirty}, 1, "fix its //go:build line"},
		{"invalid go", []string{invalid}, 2, ""},
		{"missing dir", []string{filepath.Join(clean, "none")}, 2, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer

			code := run(tc.args, &stdout, &stderr)
			if code != tc.code {
				t.Fatalf("run = %d; want %d (stderr %q)", code, tc.code, stderr.String())
			}

			if !strings.Contains(stdout.String(), tc.output) {
				t.Errorf("stdout = %q; want it to contain %q", stdout.String(), tc.output)
			}
		})
	}
}

func TestRunDefaultsToCurrentDir(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a_test.go"), "//go:build !functional && !integration\n\npackage a\n")
	t.Chdir(dir)

	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d; want 0 (stdout %q)", code, stdout.String())
	}
}
