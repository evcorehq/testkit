# testlevels

```sh
go install github.com/evcorehq/testkit/cmd/testlevels@latest
```

Command testlevels checks every Go test file under the given directories
(default ".") against the EVCore test levels. It prints one line per problem and
exits with status 1 when it finds any.

Usage:

```text
go run github.com/evcorehq/testkit/cmd/testlevels@latest [dir ...]
```

This package is part of [`testkit`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
