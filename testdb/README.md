# testdb

```go
import "github.com/evcorehq/testkit/testdb"
```

Package testdb gives each integration test its own PostgreSQL database.

[Run] starts one PostgreSQL container for the test binary with Testcontainers,
builds a template database and migrates it once. [Pool] then clones the template
for one test and drops the clone when the test ends, so tests never see each
other's rows and never touch a developer's database.

Every package that uses testdb has an untagged testmain_test.go:

```go
func TestMain(m *testing.M) { os.Exit(testdb.Run(m, migrate.Up)) }
```

Each integration test then takes a database of its own:

```go
func TestSaveStation(t *testing.T) {
    t.Parallel()

    database := testdb.Pool(t)
    // Use database. It goes away when the test ends.
}
```

[Traced] also counts the statements, to prove that a call does not send one
query for each row.

The package reference also explains:

- [Docker](https://pkg.go.dev/github.com/evcorehq/testkit/testdb#hdr-Docker)

## Reference

| Name | What it is |
| --- | --- |
| [`Pool`](https://pkg.go.dev/github.com/evcorehq/testkit/testdb#Pool) | Pool returns a database cloned from the migrated template, for this test alone. |
| [`Run`](https://pkg.go.dev/github.com/evcorehq/testkit/testdb#Run) | Run starts the container, migrates the template with migrate (nil for an empty schema), runs the tests and stops the container. |
| [`Counter`](https://pkg.go.dev/github.com/evcorehq/testkit/testdb#Counter) | Counter counts the statements sent on a Traced database. |
| [`Traced`](https://pkg.go.dev/github.com/evcorehq/testkit/testdb#Traced) | Traced is Pool with a Counter of every statement sent, for query-count tests (no N+1). |
| [`MigrateFunc`](https://pkg.go.dev/github.com/evcorehq/testkit/testdb#MigrateFunc) | MigrateFunc applies the schema to an empty database. |
| [`Image`](https://pkg.go.dev/github.com/evcorehq/testkit/testdb#Image) | Image is the PostgreSQL image every integration test runs on. |
| [`RequireDockerEnv`](https://pkg.go.dev/github.com/evcorehq/testkit/testdb#RequireDockerEnv) | RequireDockerEnv is the environment variable that turns a missing Docker into a failure. |
| [`ErrNotStarted`](https://pkg.go.dev/github.com/evcorehq/testkit/testdb#ErrNotStarted) | ErrNotStarted is reported when Pool is called before Run. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/testkit/testdb).
This package is part of [`testkit`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Pool]: https://pkg.go.dev/github.com/evcorehq/testkit/testdb#Pool
[Run]: https://pkg.go.dev/github.com/evcorehq/testkit/testdb#Run
[Traced]: https://pkg.go.dev/github.com/evcorehq/testkit/testdb#Traced
