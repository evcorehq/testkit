# pkgreadme

```sh
go install github.com/evcorehq/testkit/cmd/pkgreadme@latest
```

Command pkgreadme writes a README.md for each package inside a Go module.

Run it in the root folder of the module. It writes the README of every package
below the root from the package comment, the exported names and the first
runnable example. It leaves these alone:

- The README of the module root, which a person writes.
- Any other README that a person wrote.
- The folders testdata and vendor, hidden folders and nested modules.

## Usage

```text
go run github.com/evcorehq/testkit/cmd/pkgreadme@latest [-check] [dir]
```

With -check it writes nothing. It prints each README that is missing or out of
date, and exits with status 1 if there is one. Use it in CI, so a README never
differs from the code.

## Exit status

- 0: every README is up to date.
- 1: with -check, a README is missing or out of date.
- 2: the module could not be read, or a README could not be written.

This package is part of [`testkit`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
