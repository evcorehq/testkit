//go:build !functional && !integration

package testlevels_test

import (
	"fmt"

	"github.com/evcorehq/testkit/testlevels"
)

// A unit test that reads a file belongs to another level.
func ExampleCheck() {
	source := []byte(`//go:build !functional && !integration

package meter

import "os"

var file, err = os.Open("meter.json")
`)

	problems, err := testlevels.Check("meter_test.go", source)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, problem := range problems {
		fmt.Println(problem)
	}
	// Output:
	// meter_test.go: unit test file imports "os"; move it to *_functional_test.go
}

// The name of a test file gives its level.
func ExampleLevelOf() {
	for _, name := range []string{
		"meter_test.go",
		"meter_functional_test.go",
		"meter_integration_test.go",
		"testmain_test.go",
	} {
		level, err := testlevels.LevelOf(name)
		if err != nil {
			fmt.Println(err)

			return
		}

		fmt.Println(name, level)
	}
	// Output:
	// meter_test.go unit
	// meter_functional_test.go functional
	// meter_integration_test.go integration
	// testmain_test.go shared
}
