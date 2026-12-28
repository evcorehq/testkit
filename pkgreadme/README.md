# pkgreadme

```go
import "github.com/evcorehq/testkit/pkgreadme"
```

Package pkgreadme writes the README.md of a Go package from its source.

A package that lives inside another one needs a README for the reader who
arrives on GitHub, but a copy of the package comment goes out of date. [Render]
builds the README from what the compiler and the tests already check: the
package comment, the exported names with the first sentence of their comments,
the fields that a caller fills in, and the first runnable example. To improve
the README, improve the package comment or the example.

The package reference also explains:

- [What the README holds](https://pkg.go.dev/github.com/evcorehq/testkit/pkgreadme#hdr-What_the_README_holds)
- [READMEs written by hand](https://pkg.go.dev/github.com/evcorehq/testkit/pkgreadme#hdr-READMEs_written_by_hand)

## Example

Write the README of a package, and print its first lines.

```go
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
```

Output:

```text
# coverfloor
true
```

## Reference

| Name | What it is |
| --- | --- |
| [`IsGenerated`](https://pkg.go.dev/github.com/evcorehq/testkit/pkgreadme#IsGenerated) | IsGenerated reports whether Render wrote the README. |
| [`Render`](https://pkg.go.dev/github.com/evcorehq/testkit/pkgreadme#Render) | Render returns the README.md of the package. |
| [`Source`](https://pkg.go.dev/github.com/evcorehq/testkit/pkgreadme#Source) | Source names the package that Render reads. |
| [`ErrNoPackage`](https://pkg.go.dev/github.com/evcorehq/testkit/pkgreadme#ErrNoPackage) | ErrNoPackage is returned by Render for a folder without a Go package that builds on linux/amd64. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/testkit/pkgreadme).
This package is part of [`testkit`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Render]: https://pkg.go.dev/github.com/evcorehq/testkit/pkgreadme#Render
