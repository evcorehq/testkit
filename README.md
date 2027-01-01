# testkit

[![CI](https://github.com/evcorehq/testkit/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/testkit/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/testkit.svg)](https://pkg.go.dev/github.com/evcorehq/testkit)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/testkit?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`testkit` provides the shared test tools of the EVCore repositories: the
testdb PostgreSQL helper, the coverfloor and testlevels checks, and the
pkgreadme generator.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. Other repositories pin this module by commit until v1.0.0.
> [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

`testkit` holds the test tools that every Go repository of EVCore shares, so
each repository enforces the testing policy ([docs/testing.md](docs/testing.md))
the same way.

| Package | What it does |
| --- | --- |
| [`testdb`](testdb) | Gives each integration test its own PostgreSQL 16 database, cloned from a migrated template in one Testcontainers container per test binary |
| [`coverfloor`](coverfloor), [`cmd/coverfloor`](cmd/coverfloor) | Holds each package to a minimum statement coverage, read from `go test -cover` output |
| [`testlevels`](testlevels), [`cmd/testlevels`](cmd/testlevels) | Checks that each test file belongs to one test level (unit, functional, integration, end-to-end) |
| [`pkgreadme`](pkgreadme), [`cmd/pkgreadme`](cmd/pkgreadme) | Writes the README of each package inside a module from its Go comments and its examples, and checks that it is up to date |

It never runs in production code: only test files and `make` targets use it.

`testkit` is one piece of the evcore OCPP engine. Every piece can be used
alone, by any project.

## Requirements

- Go 1.26 or later.

## Install

```sh
go get github.com/evcorehq/testkit
```

## Usage

Give a package that uses PostgreSQL an untagged `testmain_test.go`:

```go
func TestMain(m *testing.M) { os.Exit(testdb.Run(m, migrate.Up)) }
```

Then each integration test takes its own database:

```go
db := testdb.Pool(t)
```

Run the checks from a `Makefile`:

```sh
go test -race -cover ./... | tee reports/test.txt
go run github.com/evcorehq/testkit/cmd/coverfloor@latest -floor 90 -cmd-floor 50 reports/test.txt
go run github.com/evcorehq/testkit/cmd/testlevels@latest .
go run github.com/evcorehq/testkit/cmd/pkgreadme@latest -check .
```

Write the README of every package inside the module, then commit them:

```sh
go run github.com/evcorehq/testkit/cmd/pkgreadme@latest .
```

It leaves the README of the module root alone, and every other README that a
person wrote.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| [`github.com/jackc/pgx/v5`](https://github.com/jackc/pgx) | PostgreSQL driver of `testdb` |
| [`github.com/testcontainers/testcontainers-go`](https://github.com/testcontainers/testcontainers-go) | Starts the PostgreSQL 16 container of `testdb` |

## Documentation

- [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/testkit): the API
  reference and the runnable examples.
- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
