# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- Add `testdb`, which gives each integration test its own PostgreSQL 19
  database cloned from a migrated template.
- Add `coverfloor` and `cmd/coverfloor`, which hold each package to a
  minimum statement coverage.
- Add `testlevels` and `cmd/testlevels`, which check that each test file
  belongs to one test level.

### Build System

- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.
- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.
