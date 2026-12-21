//go:build !functional && !integration

package testlevels_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/testkit/testlevels"
)

const (
	unitFile        = "a_test.go"
	functionalFile  = "a_functional_test.go"
	integrationFile = "a_integration_test.go"
	testmainFile    = "testmain_test.go"

	unitTag        = "//go:build !functional && !integration\n\n"
	functionalTag  = "//go:build !unit && !integration\n\n"
	integrationTag = "//go:build !unit && !functional\n\n"

	packageA      = "package a\n"
	importTesting = "import \"testing\"\n"
	importTestdb  = "import _ \"github.com/evcorehq/testkit/testdb\"\n"

	functionalRun  = "-tags=functional"
	integrationRun = "-tags=integration"
	unitRun        = "-tags=unit"
	importsTestdb  = "imports testdb"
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

	_, err := testlevels.LevelOf("foo.go")
	if !errors.Is(err, testlevels.ErrNotTestFile) {
		t.Errorf("LevelOf(foo.go) error = %v; want ErrNotTestFile", err)
	}
}

type checkCase struct {
	name string
	path string
	src  string
	want []string // substrings, one per expected problem; nil means clean
}

func checkCases() []checkCase {
	cases := append(cleanCases(), constraintCases()...)

	return append(cases, importCases()...)
}

func cleanCases() []checkCase {
	return []checkCase{
		{
			"unit clean", unitFile,
			unitTag + packageA + importTesting +
				"func TestA(t *testing.T) {}\n",
			nil,
		},
		{
			"unit with platform tag", unitFile,
			"//go:build !functional && !integration && !(386 || arm)\n\n" +
				packageA,
			nil,
		},
		{
			"functional clean", functionalFile,
			functionalTag + packageA + "import \"os\"\ntype fake struct{}\n" +
				"func (fake) M() {}\nvar _ = os.Getenv\n",
			nil,
		},
		{
			"integration clean", integrationFile,
			integrationTag + packageA + importTestdb,
			nil,
		},
		{"e2e clean", "a_e2e_test.go", "//go:build e2e\n\n" + packageA, nil},
		{"testmain clean", testmainFile, packageA + "import \"os\"\n", nil},
	}
}

func constraintCases() []checkCase {
	return []checkCase{
		{
			"unit without tag", unitFile, packageA,
			[]string{functionalRun, integrationRun},
		},
		{
			"unit with functional tag", unitFile, functionalTag + packageA,
			[]string{
				"built by go test " + functionalRun,
				"left out of go test " + unitRun,
			},
		},
		{
			"functional without tag", functionalFile, packageA,
			[]string{integrationRun, unitRun},
		},
		{
			"e2e without tag", "a_e2e_test.go", packageA,
			[]string{functionalRun, integrationRun, unitRun, "plain go test"},
		},
		{
			"testmain with level tag", testmainFile, unitTag + packageA,
			[]string{functionalRun, integrationRun},
		},
	}
}

func importCases() []checkCase {
	return []checkCase{
		{
			"unit imports os", unitFile,
			unitTag + packageA + "import \"os\"\n",
			[]string{`imports "os"`},
		},
		{
			"unit imports httptest", unitFile,
			unitTag + packageA + "import \"net/http/httptest\"\n",
			[]string{`"net/http/httptest"`},
		},
		{
			"unit calls TempDir", unitFile,
			unitTag + packageA + importTesting +
				"func TestA(t *testing.T) { _ = t.TempDir() }\n",
			[]string{"calls TempDir"},
		},
		{
			"unit calls Setenv", unitFile,
			unitTag + packageA + importTesting +
				"func TestA(t *testing.T) { t.Setenv(\"A\", \"b\") }\n",
			[]string{"calls Setenv"},
		},
		{
			"unit declares method", unitFile,
			unitTag + packageA + "type fake struct{}\n" +
				"func (fake) Save() error { return nil }\n",
			[]string{"declares method Save"},
		},
		{
			"unit imports testdb", unitFile,
			unitTag + packageA + importTestdb,
			[]string{importsTestdb},
		},
		{
			"functional imports testdb", functionalFile,
			functionalTag + packageA + importTestdb,
			[]string{importsTestdb},
		},
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	for _, testCase := range checkCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			assertCheck(t, testCase)
		})
	}
}

func assertCheck(t *testing.T, testCase checkCase) {
	t.Helper()

	got, err := testlevels.Check(testCase.path, []byte(testCase.src))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}

	if len(got) != len(testCase.want) {
		t.Fatalf(
			"Check = %q; want %d problem(s) matching %q",
			got,
			len(testCase.want),
			testCase.want,
		)
	}

	for index, want := range testCase.want {
		if !strings.Contains(got[index], want) {
			t.Errorf(
				"problem %d = %q; want it to contain %q",
				index,
				got[index],
				want,
			)
		}
	}
}

func TestCheckRejectsInvalidGo(t *testing.T) {
	t.Parallel()

	_, err := testlevels.Check(unitFile, []byte("package"))
	if err == nil {
		t.Fatal("Check(invalid Go) error = nil; want a parse error")
	}
}
