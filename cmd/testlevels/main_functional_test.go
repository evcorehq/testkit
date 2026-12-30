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
	dirMode   = 0o750
	fileMode  = 0o600
	unitFile  = "a_test.go"
	unitClean = "//go:build !functional && !integration\n\npackage a\n"
	broken    = "package broken\n"
	wantedFix = "fix its //go:build line"
)

type runCase struct {
	name   string
	args   []string
	code   int
	output string
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	err := os.MkdirAll(filepath.Dir(path), dirMode)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(content), fileMode)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	clean := t.TempDir()
	writeFile(t, filepath.Join(clean, unitFile), unitClean)
	writeFile(t, filepath.Join(clean, "testdata", "b_test.go"), broken)
	writeFile(t, filepath.Join(clean, ".git", "c_test.go"), broken)
	writeFile(t, filepath.Join(clean, "a.go"), "package a\n")

	dirty := t.TempDir()
	writeFile(t, filepath.Join(dirty, unitFile), "package a\n")

	invalid := t.TempDir()
	writeFile(t, filepath.Join(invalid, unitFile), "package\n")

	link := filepath.Join(t.TempDir(), "link")

	err := os.Symlink(dirty, link)
	if err != nil {
		t.Fatal(err)
	}

	cases := []runCase{
		{"clean", []string{clean}, statusPass, ""},
		{
			"problems",
			[]string{dirty},
			statusProblems,
			wantedFix,
		},
		{
			"symbolic link to problems",
			[]string{link},
			statusProblems,
			wantedFix,
		},
		{"invalid go", []string{invalid}, statusError, ""},
		{
			"missing dir",
			[]string{filepath.Join(clean, "none")},
			statusError, "",
		},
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

	code := run(testCase.args, &stdout, &stderr)
	if code != testCase.code {
		t.Fatalf(
			"run = %d; want %d (stderr %q)",
			code,
			testCase.code,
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

func TestRunDefaultsToCurrentDir(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, unitFile), unitClean)
	t.Chdir(dir)

	var stdout, stderr bytes.Buffer

	code := run([]string{}, &stdout, &stderr)
	if code != statusPass {
		t.Fatalf("run = %d; want 0 (stdout %q)", code, stdout.String())
	}
}
