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
	goMod     = "module example.com/charge\n\ngo 1.26\n"
	source    = "// Package a does one thing.\npackage a\n"
	folder    = "a"
	goFile    = "a.go"
	checkFlag = "-check"
	byHand    = "# a\n\nWritten by hand.\n"
)

func writeFile(t *testing.T, content string, elements ...string) string {
	t.Helper()

	path := filepath.Join(elements...)

	err := os.MkdirAll(filepath.Dir(path), dirMode)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(content), fileMode)
	if err != nil {
		t.Fatal(err)
	}

	return path
}

func checkRun(t *testing.T, want int, args ...string) string {
	t.Helper()

	var stdout, stderr bytes.Buffer

	code := run(args, &stdout, &stderr)
	if code != want {
		t.Fatalf("run(%q) = %d; want %d (stderr %q)",
			args, code, want, stderr.String())
	}

	return stdout.String()
}

func TestRunWritesThenPassesTheCheck(t *testing.T) {
	t.Parallel()

	// The command prints resolved paths. The temporary folder is behind a
	// symbolic link on macOS and has a short name on Windows.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	writeFile(t, goMod, dir, moduleFile)
	writeFile(t, source, dir, "root.go")
	writeFile(t, source, dir, folder, goFile)
	writeFile(t, "no Go here", dir, "docs", "note.txt")

	readme := filepath.Join(dir, folder, readmeFile)

	listed := checkRun(t, statusStale, checkFlag, dir)
	if strings.TrimSpace(listed) != readme {
		t.Errorf("run -check lists %q; want only %q", listed, readme)
	}

	_, err = os.Stat(readme)
	if err == nil {
		t.Error("run -check wrote a README")
	}

	checkRun(t, statusPass, dir)

	content, err := os.ReadFile(readme)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(content), "Package a does one thing.") {
		t.Errorf("README = %q; want the package comment", content)
	}

	checkRun(t, statusPass, checkFlag, dir)

	_, err = os.Stat(filepath.Join(dir, readmeFile))
	if err == nil {
		t.Error("run wrote the README of the module root")
	}
}

func TestRunLeavesOtherFoldersAlone(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, goMod, dir, moduleFile)
	writeFile(t, source, dir, folder, goFile)
	kept := writeFile(t, byHand, dir, folder, readmeFile)

	for _, skipped := range []string{"testdata", "vendor", ".cache", "_old"} {
		writeFile(t, source, dir, skipped, goFile)
	}

	writeFile(t, goMod, dir, "nested", moduleFile)
	writeFile(t, source, dir, "nested", goFile)

	listed := checkRun(t, statusPass, dir)
	if listed != "" {
		t.Errorf("run changed %q; want nothing", listed)
	}

	content, err := os.ReadFile(kept) //nolint:gosec // a test folder.
	if err != nil {
		t.Fatal(err)
	}

	if string(content) != byHand {
		t.Errorf("README = %q; want it as it was", content)
	}
}

// go.mod can have spaces before the module line and quotes around the path, and
// the folder can be a symbolic link.
func TestRunFindsTheModule(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, "  module \"example.com/\\x6d\"\n", dir, moduleFile)
	writeFile(t, source, dir, folder, goFile)

	target := filepath.Join(t.TempDir(), "link")

	err := os.Symlink(dir, target)
	if err != nil {
		t.Fatal(err)
	}

	checkRun(t, statusStale, checkFlag, target)
	checkRun(t, statusPass, target)

	//nolint:gosec // a test folder.
	content, err := os.ReadFile(filepath.Join(dir, folder, readmeFile))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(content), "import \"example.com/m/") {
		t.Errorf("README = %q; want the path without its quotes", content)
	}
}

// When a README cannot be written, the one that was there stays.
func TestRunKeepsTheOldFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, goMod, dir, moduleFile)
	writeFile(t, source, dir, folder, goFile)
	checkRun(t, statusPass, dir)

	readme := filepath.Join(dir, folder, readmeFile)

	before, err := os.ReadFile(readme) //nolint:gosec // a test folder.
	if err != nil {
		t.Fatal(err)
	}

	changed := source + "\n// New is new.\nfunc New() {}\n"
	writeFile(t, changed, dir, folder, goFile)
	writeFile(t, "in the way", dir, folder, readmeFile+".next", "file")
	checkRun(t, statusError, dir)

	after, err := os.ReadFile(readme) //nolint:gosec // a test folder.
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Errorf("README = %q; want it as it was", after)
	}
}

func TestRunErrors(t *testing.T) {
	t.Parallel()

	unnamed := t.TempDir()
	writeFile(t, "go 1.26\n", unnamed, moduleFile)

	broken := t.TempDir()
	writeFile(t, goMod, broken, moduleFile)
	writeFile(t, "package\n", broken, folder, goFile)

	for _, args := range [][]string{
		{t.TempDir()},
		{unnamed},
		{broken},
		{"one", "two"},
		{"-unknown"},
	} {
		checkRun(t, statusError, args...)
	}
}
