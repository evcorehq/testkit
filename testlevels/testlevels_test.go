//go:build !functional && !integration

package testlevels_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/testkit/testlevels"
)

func TestLevelOf(t *testing.T) {
	t.Parallel()

	cases := map[string]testlevels.Level{
		"a/foo_test.go":           testlevels.Unit,
		"example_foo_test.go":     testlevels.Unit,
		"foo_functional_test.go":  testlevels.Functional,
		"foo_integration_test.go": testlevels.Integration,
		"foo_e2e_test.go":         testlevels.EndToEnd,
		"x/testmain_test.go":      testlevels.Shared,
	}
	for path, want := range cases {
		got, err := testlevels.LevelOf(path)
		if err != nil || got != want {
			t.Errorf("LevelOf(%q) = %q, %v; want %q", path, got, err, want)
		}
	}

	if _, err := testlevels.LevelOf("foo.go"); !errors.Is(err, testlevels.ErrNotTestFile) {
		t.Errorf("LevelOf(foo.go) error = %v; want ErrNotTestFile", err)
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	const (
		unitTag        = "//go:build !functional && !integration\n\n"
		functionalTag  = "//go:build !unit && !integration\n\n"
		integrationTag = "//go:build !unit && !functional\n\n"
	)

	cases := []struct {
		name string
		path string
		src  string
		want []string // substrings, one per expected problem; nil means clean
	}{
		{"unit clean", "a_test.go", unitTag + "package a\nimport \"testing\"\nfunc TestA(t *testing.T) {}\n", nil},
		{"unit with platform tag", "a_test.go", "//go:build !functional && !integration && !(386 || arm)\n\npackage a\n", nil},
		{"functional clean", "a_functional_test.go", functionalTag + "package a\nimport \"os\"\ntype fake struct{}\nfunc (fake) M() {}\nvar _ = os.Getenv\n", nil},
		{"integration clean", "a_integration_test.go", integrationTag + "package a\nimport _ \"github.com/evcorehq/testkit/testdb\"\n", nil},
		{"e2e clean", "a_e2e_test.go", "//go:build e2e\n\npackage a\n", nil},
		{"testmain clean", "testmain_test.go", "package a\nimport \"os\"\n", nil},
		{"unit without tag", "a_test.go", "package a\n", []string{"-tags=functional", "-tags=integration"}},
		{"unit with functional tag", "a_test.go", functionalTag + "package a\n", []string{"built by go test -tags=functional", "left out of go test -tags=unit"}},
		{"functional without tag", "a_functional_test.go", "package a\n", []string{"-tags=integration", "-tags=unit"}},
		{"e2e without tag", "a_e2e_test.go", "package a\n", []string{"-tags=functional", "-tags=integration", "-tags=unit", "plain go test"}},
		{"testmain with level tag", "testmain_test.go", unitTag + "package a\n", []string{"-tags=functional", "-tags=integration"}},
		{"unit imports os", "a_test.go", unitTag + "package a\nimport \"os\"\n", []string{`imports "os"`}},
		{"unit imports httptest", "a_test.go", unitTag + "package a\nimport \"net/http/httptest\"\n", []string{`"net/http/httptest"`}},
		{"unit calls TempDir", "a_test.go", unitTag + "package a\nimport \"testing\"\nfunc TestA(t *testing.T) { _ = t.TempDir() }\n", []string{"calls TempDir"}},
		{"unit calls Setenv", "a_test.go", unitTag + "package a\nimport \"testing\"\nfunc TestA(t *testing.T) { t.Setenv(\"A\", \"b\") }\n", []string{"calls Setenv"}},
		{"unit declares method", "a_test.go", unitTag + "package a\ntype fake struct{}\nfunc (fake) Save() error { return nil }\n", []string{"declares method Save"}},
		{"unit imports testdb", "a_test.go", unitTag + "package a\nimport _ \"github.com/evcorehq/testkit/testdb\"\n", []string{"imports testdb"}},
		{"functional imports testdb", "a_functional_test.go", functionalTag + "package a\nimport _ \"github.com/evcorehq/testkit/testdb\"\n", []string{"imports testdb"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := testlevels.Check(tc.path, []byte(tc.src))
			if err != nil {
				t.Fatalf("Check: %v", err)
			}

			if len(got) != len(tc.want) {
				t.Fatalf("Check = %q; want %d problem(s) matching %q", got, len(tc.want), tc.want)
			}

			for index, want := range tc.want {
				if !strings.Contains(got[index], want) {
					t.Errorf("problem %d = %q; want it to contain %q", index, got[index], want)
				}
			}
		})
	}
}

func TestCheckRejectsInvalidGo(t *testing.T) {
	t.Parallel()

	if _, err := testlevels.Check("a_test.go", []byte("package")); err == nil {
		t.Fatal("Check(invalid Go) error = nil; want a parse error")
	}
}
