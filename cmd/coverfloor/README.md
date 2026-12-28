# coverfloor

```sh
go install github.com/evcorehq/testkit/cmd/coverfloor@latest
```

Command coverfloor fails when a Go package is below its coverage floor. It reads
go test -cover output from a file, or from standard input when the file is "-"
or missing.

Usage:

```text
go test -cover ./... | tee test.txt
go run github.com/evcorehq/testkit/cmd/coverfloor@latest \
    -floor 90 test.txt
```

This package is part of [`testkit`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
