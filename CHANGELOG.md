# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.2.0] - 2027-01-01

### ⚠ BREAKING CHANGES

- `testdb` starts PostgreSQL 16, not 19. That is the oldest version that EVCore
  supports, so a test fails when the code needs a later one.

### Build System

- CI keeps the Go modules and the compiled code between runs, and skips its jobs
  on `main` when a pull request passed with the same files.
- `govulncheck` runs in the Test job of a pull request. The Security workflow
  runs every Sunday only.
- `scripts/release.sh` does not fuzz again: Full tests did it for the same files.

## [v0.1.1] - 2026-12-30

### Bug Fixes

- `testdb.Run` fails when the migration of the template fails. Before, it took
  each error of its start for a missing Docker, so a plain `go test` skipped all
  database tests and passed.
- `testlevels` checks a folder that is given by a symbolic link. Before, it
  checked nothing and passed.

### Documentation

- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.

### Build System

- `scripts/release.sh` stops when the Full tests workflow did not pass for the
  files that it releases.
- CI and the Weekly workflow run the tests on the latest stable Go only. The
  other CI jobs still compile the module with the minimum version in `go.mod`.
- CI runs the short checks in one job. The Weekly workflow runs on Sundays and on
  `release/` branches, not on each merge to `main`. The Dependency Review
  workflow is removed; `govulncheck` still checks each pull request.
- The workflow Weekly is now Full tests, and Weekly Security is now Security.
- `make test-fuzz` fails when a package does not compile. Before, it left out the
  fuzz targets of that package and passed.
- CI also shows the compile errors of `go vet` at their line in the pull request.
- CI shows the last diagnostic of a tool also when its output has no line break
  at the end.
- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff`, the check for a breaking change in CI and the annotations of
  CI handle a base without a `go.mod`, a long list of commits and a file name
  with a comma.

## [v0.1.0] - 2026-12-28

The first release. The API can change in any version before v1.0.0.

### Features

- Add `testdb`, which gives each integration test its own PostgreSQL 19
  database cloned from a migrated template.
- Add `coverfloor` and `cmd/coverfloor`, which hold each package to a
  minimum statement coverage.
- Add `testlevels` and `cmd/testlevels`, which check that each test file
  belongs to one test level.
- Add `pkgreadme` and `cmd/pkgreadme`, which write the README of each package
  inside a module from its Go comments and its examples. With `-check`, the
  command fails when a README is missing or out of date.

### Documentation

- Every package inside the module has a README, and `coverfloor`,
  `testlevels` and `pkgreadme` have runnable examples.

### Build System

- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.
- The tests of `cmd/pkgreadme` pass on macOS and Windows, where the path of the
  temporary folder is not its resolved path.
- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.
