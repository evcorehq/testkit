# testlevels

```go
import "github.com/evcorehq/testkit/testlevels"
```

Package testlevels checks that each Go test file belongs to exactly one test
level, as the EVCore testing policy defines them.

The level of a file comes from its name:

```text
*_test.go              unit
*_functional_test.go   functional
*_integration_test.go  integration
*_e2e_test.go          end-to-end
testmain_test.go       shared (no level)
```

[Check] reports a file whose build constraint does not select it for its level
alone, a unit or functional file that imports testdb, and a unit file that
depends on anything outside pure code. The command cmd/testlevels runs it on
every test file of a module.

## Example

A unit test that reads a file belongs to another level.

```go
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
```

Output:

```text
meter_test.go: unit test file imports "os"; move it to *_functional_test.go
```

## Reference

| Name | What it is |
| --- | --- |
| [`Check`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#Check) | Check parses one test file and returns every rule it breaks. |
| [`Level`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#Level) | Level is the test level of a file. |
| [`LevelOf`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#LevelOf) | LevelOf returns the level a test file declares by its name. |
| [`Unit`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#Unit) | Unit tests run pure code: no disk, no network, no process. |
| [`Functional`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#Functional) | Functional tests run a package with test doubles, files or a local server. |
| [`Integration`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#Integration) | Integration tests run on a real PostgreSQL, through testdb. |
| [`EndToEnd`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#EndToEnd) | EndToEnd tests run whole programs. |
| [`Shared`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#Shared) | Shared is testmain_test.go, which belongs to every level. |
| [`TestdbImport`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#TestdbImport) | TestdbImport is the import path of the integration database helper. |
| [`ErrNotTestFile`](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#ErrNotTestFile) | ErrNotTestFile is returned by LevelOf for a file that is not a Go test file. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/testkit/testlevels).
This package is part of [`testkit`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Check]: https://pkg.go.dev/github.com/evcorehq/testkit/testlevels#Check
