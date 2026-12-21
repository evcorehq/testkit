// Package testkit holds the shared test tools of the EVCore repositories.
//
// The root package has no code. The tools are in sub-packages:
//
//   - [github.com/evcorehq/testkit/testdb] gives each integration test its
//     own PostgreSQL 19 database, cloned from a migrated template in a
//     Testcontainers container.
//   - [github.com/evcorehq/testkit/coverfloor] holds each package to a
//     minimum statement coverage. The command cmd/coverfloor runs it on the
//     output of go test -cover.
//   - [github.com/evcorehq/testkit/testlevels] checks that each test file
//     belongs to one test level. The command cmd/testlevels runs it on a
//     module.
//
// The testing policy that these tools enforce is in docs/testing.md.
package testkit
