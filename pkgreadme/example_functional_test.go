//go:build !unit && !integration

package pkgreadme_test

import (
	"fmt"
	"strings"

	"github.com/evcorehq/testkit/pkgreadme"
)

// Write the README of a package, and print its first lines.
func ExampleRender() {
	readme, err := pkgreadme.Render(pkgreadme.Source{
		Dir:        "../coverfloor",
		ImportPath: "github.com/evcorehq/testkit/coverfloor",
		ModulePath: "github.com/evcorehq/testkit",
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	header, _, _ := strings.Cut(string(readme), "\n\n")
	fmt.Println(header)
	fmt.Println(pkgreadme.IsGenerated(readme))
	// Output:
	// # coverfloor
	// true
}
