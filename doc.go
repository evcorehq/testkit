// Package testkit holds the shared test tools of the EVCore repositories.
//
// The root package has no code. The tools are in sub-packages:
//
//   - [github.com/evcorehq/testkit/testdb] gives each integration test its
//     own PostgreSQL 16 database, cloned from a migrated template in a
//     Testcontainers container.
//   - [github.com/evcorehq/testkit/coverfloor] holds each package to a
//     minimum statement coverage. The command cmd/coverfloor runs it on the
//     output of go test -cover.
//   - [github.com/evcorehq/testkit/testlevels] checks that each test file
//     belongs to one test level. The command cmd/testlevels runs it on a
//     module.
//   - [github.com/evcorehq/testkit/pkgreadme] writes the README.md of a
//     package from its comments and its examples. The command cmd/pkgreadme
//     runs it on every package of a module, and its flag -check fails when
//     a README is out of date.
//
// None of them belongs in a program: only test files and make targets use
// them.
//
// # Use the checks in a Makefile
//
//	TESTKIT := github.com/evcorehq/testkit/cmd
//
//	check:
//		mkdir -p reports
//		go test -race -cover ./... | tee reports/test.txt
//		go run $(TESTKIT)/coverfloor@latest -floor 90 reports/test.txt
//		go run $(TESTKIT)/testlevels@latest .
//		go run $(TESTKIT)/pkgreadme@latest -check .
//
// # Testing policy
//
// The testing policy that these tools enforce is
// docs/testing.md in https://github.com/evcorehq/testkit.
package testkit
