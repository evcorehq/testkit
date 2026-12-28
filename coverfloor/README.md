# coverfloor

```go
import "github.com/evcorehq/testkit/coverfloor"
```

Package coverfloor holds each Go package to a minimum statement coverage, as the
EVCore testing policy asks.

It reads the output of go test -cover (one line per package) and returns every
package below its floor. A package under a cmd directory has its own, lower
floor.

[Parse] reads the output into one [Result] for each package. [Check] compares
the results with the [Floors] and returns a [Shortfall] for each package that
misses its floor. The command cmd/coverfloor does both, for a Makefile or CI.

## Example

Read the output of go test -cover, and list the packages below their floor.

```go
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
```

Output:

```text
example.com/charge/meter: coverage 71.0%, floor 90%
```

## Reference

| Name | What it is |
| --- | --- |
| [`Floors`](https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Floors) | Floors are the minimum coverage percentages. |
| [`Result`](https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Result) | Result is the coverage of one package. |
| [`Parse`](https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Parse) | Parse reads go test -cover output and returns the coverage of each package, in the order they appear. |
| [`Shortfall`](https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Shortfall) | Shortfall is a package below its floor. |
| [`Check`](https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Check) | Check returns every result below its floor. |
| [`ErrNoCoverage`](https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#ErrNoCoverage) | ErrNoCoverage is returned by Parse when the output holds no coverage line: go test ran without -cover, or every package failed to build. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor).
This package is part of [`testkit`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Check]: https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Check
[Floors]: https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Floors
[Parse]: https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Parse
[Result]: https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Result
[Shortfall]: https://pkg.go.dev/github.com/evcorehq/testkit/coverfloor#Shortfall
