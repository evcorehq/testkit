//go:build !functional && !integration

package coverfloor_test

import (
	"fmt"
	"strings"

	"github.com/evcorehq/testkit/coverfloor"
)

// Read the output of go test -cover, and list the packages below their floor.
func Example() {
	output := strings.NewReader(
		"ok  \texample.com/charge\t0.01s\tcoverage: 93.6% of statements\n" +
			"ok  \texample.com/charge/meter\t0.01s\t" +
			"coverage: 71.0% of statements\n" +
			"ok  \texample.com/charge/cmd/tool\t0.01s\t" +
			"coverage: 55.0% of statements\n",
	)

	results, err := coverfloor.Parse(output)
	if err != nil {
		fmt.Println(err)

		return
	}

	const floor, commandFloor = 90, 50

	floors := coverfloor.Floors{
		Package: floor, Command: commandFloor, Skip: nil,
	}
	for _, shortfall := range coverfloor.Check(results, floors) {
		fmt.Println(shortfall)
	}
	// Output:
	// example.com/charge/meter: coverage 71.0%, floor 90%
}
