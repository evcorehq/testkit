// Package testdb gives each integration test its own PostgreSQL database.
//
// [Run] starts one PostgreSQL container for the test binary with
// Testcontainers, builds a template database and migrates it once. [Pool]
// then clones the template for one test and drops the clone when the test
// ends, so tests never see each other's rows and never touch a developer's
// database.
//
// Every package that uses testdb has an untagged testmain_test.go:
//
//	func TestMain(m *testing.M) { os.Exit(testdb.Run(m, migrate.Up)) }
//
// Each integration test then takes a database of its own:
//
//	func TestSaveStation(t *testing.T) {
//		t.Parallel()
//
//		database := testdb.Pool(t)
//		// Use database. It goes away when the test ends.
//	}
//
// [Traced] also counts the statements, to prove that a call does not send one
// query for each row.
//
// # Docker
//
// When the container does not start, [Pool] skips the test. With
// TESTDB_REQUIRE_DOCKER=1 (set by make test-integration and CI), [Run] fails
// instead. A migration that fails is never a reason to skip: [Run] fails.
package testdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// Image is the PostgreSQL image every integration test runs on. It is the
// one place that names the version: the oldest one that EVCore supports, so a
// test fails when the code needs a later one.
const Image = "postgres:16"

// RequireDockerEnv is the environment variable that turns a missing Docker
// into a failure.
const RequireDockerEnv = "TESTDB_REQUIRE_DOCKER"

// ErrNotStarted is reported when [Pool] is called before [Run].
var ErrNotStarted = errors.New("testdb: Run was not called from TestMain")

// MigrateFunc applies the schema to an empty database. It receives the
// template database and must use the same migrations the program applies.
type MigrateFunc func(ctx context.Context, db *sql.DB) error

const (
	templateName  = "testdb_template"
	startTimeout  = 2 * time.Minute
	adminDatabase = "postgres"
	requireDocker = "1"
	// PostgreSQL logs "ready to accept connections" twice: after the init
	// scripts, then after the restart that opens it to clients.
	readyLogs  = 2
	readyLog   = "database system is ready to accept connections"
	driverName = "pgx"
	exitFailed = 1
	// noStatements is the count of a new or reset Counter.
	noStatements = 0
	// step is what each statement adds to a Counter, and each clone to the
	// database number.
	step = 1
	// decimal is the base of the database number in its name.
	decimal = 10
)

// errStartPanicked reports that Testcontainers panicked while it started the
// container; it does so when it finds no Docker host.
var errStartPanicked = errors.New("testcontainers panicked")

// errNoContainer reports that the container did not start. It is the only
// reason to skip the tests.
var errNoContainer = errors.New("no Docker")

// runState is what Run leaves for Pool: the admin connection of the
// container, or the reason to skip.
type runState struct {
	mu sync.Mutex

	started  bool
	skip     string
	adminURL string
	baseCfg  *pgx.ConnConfig
	// databases counts the clones made in this test binary, for their
	// names.
	databases atomic.Int64
}

// state is shared by Run, which TestMain calls once per test binary, and
// every Pool call of that binary.
//
//nolint:gochecknoglobals // TestMain has no other way to hand state to tests.
var state runState

// Run starts the container, migrates the template with migrate (nil for an
// empty schema), runs the tests and stops the container. It returns the exit
// code for os.Exit.
func Run(m *testing.M, migrate MigrateFunc) int {
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	defer cancel()

	container, err := start(ctx, migrate)
	if err != nil {
		if !errors.Is(err, errNoContainer) ||
			os.Getenv(RequireDockerEnv) == requireDocker {
			_, _ = fmt.Fprintln(os.Stderr, "testdb:", err)

			return exitFailed
		}

		state.mu.Lock()
		state.started = true
		state.skip = "testdb: " + err.Error()
		state.mu.Unlock()

		return m.Run()
	}

	code := m.Run()

	err = testcontainers.TerminateContainer(container)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "testdb: stop container:", err)
	}

	return code
}

func start(
	ctx context.Context,
	migrate MigrateFunc,
) (*postgres.PostgresContainer, error) {
	var (
		container *postgres.PostgresContainer
		err       error
	)

	// Testcontainers panics when no Docker host can be found.
	panicErr := catchPanic(func() {
		container, err = postgres.Run(ctx, Image,
			postgres.WithDatabase(adminDatabase),
			postgres.WithUsername(adminDatabase),
			postgres.WithPassword(adminDatabase),
			testcontainers.WithWaitStrategy(
				wait.ForLog(readyLog).
					WithOccurrence(readyLogs).
					WithStartupTimeout(startTimeout),
			),
		)
	})
	if panicErr != nil {
		return nil, fmt.Errorf("%w: %w", errNoContainer, panicErr)
	}

	if err != nil {
		return nil, fmt.Errorf("%w: start container: %w", errNoContainer, err)
	}

	err = prepare(ctx, container, migrate)
	if err != nil {
		_ = testcontainers.TerminateContainer(container)

		return nil, err
	}

	return container, nil
}

// catchPanic runs run and turns a panic into an error.
func catchPanic(run func()) error {
	var err error

	func() {
		defer func() {
			recovered := recover()
			if recovered != nil {
				err = fmt.Errorf(
					"start container: %w: %v",
					errStartPanicked,
					recovered,
				)
			}
		}()

		run()
	}()

	return err
}

// prepare builds the template in a started container and records its
// connection in state.
func prepare(
	ctx context.Context,
	container *postgres.PostgresContainer,
	migrate MigrateFunc,
) error {
	adminURL, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return fmt.Errorf("connection string: %w", err)
	}

	err = buildTemplate(ctx, adminURL, migrate)
	if err != nil {
		return err
	}

	baseCfg, err := pgx.ParseConfig(adminURL)
	if err != nil {
		return fmt.Errorf("parse connection string: %w", err)
	}

	state.mu.Lock()
	state.started = true
	state.adminURL = adminURL
	state.baseCfg = baseCfg
	state.mu.Unlock()

	return nil
}

func buildTemplate(
	ctx context.Context,
	adminURL string,
	migrate MigrateFunc,
) error {
	admin, err := sql.Open(driverName, adminURL)
	if err != nil {
		return fmt.Errorf("open admin database: %w", err)
	}

	defer func() { _ = admin.Close() }()

	_, err = admin.ExecContext(ctx, "CREATE DATABASE "+templateName)
	if err != nil {
		return fmt.Errorf("create template: %w", err)
	}

	if migrate == nil {
		return nil
	}

	cfg, err := pgx.ParseConfig(adminURL)
	if err != nil {
		return fmt.Errorf("parse connection string: %w", err)
	}

	cfg.Database = templateName

	template := stdlib.OpenDB(*cfg)

	defer func() { _ = template.Close() }()

	err = migrate(ctx, template)
	if err != nil {
		return fmt.Errorf("migrate template: %w", err)
	}

	return nil
}

// Pool returns a database cloned from the migrated template, for this test
// alone. The database is dropped when the test ends.
func Pool(tb testing.TB) *sql.DB {
	tb.Helper()

	cfg := clone(tb)

	return open(tb, cfg)
}

// Counter counts the statements sent on a [Traced] database.
type Counter struct {
	count atomic.Int64
}

// Count returns the number of statements sent so far.
func (c *Counter) Count() int64 { return c.count.Load() }

// Reset sets the count back to zero.
func (c *Counter) Reset() { c.count.Store(noStatements) }

// TraceQueryStart implements pgx.QueryTracer.
func (c *Counter) TraceQueryStart(
	ctx context.Context,
	_ *pgx.Conn,
	_ pgx.TraceQueryStartData,
) context.Context {
	c.count.Add(step)

	return ctx
}

// TraceQueryEnd implements pgx.QueryTracer.
func (*Counter) TraceQueryEnd(
	context.Context,
	*pgx.Conn,
	pgx.TraceQueryEndData,
) {
}

// Traced is [Pool] with a [Counter] of every statement sent, for query-count
// tests (no N+1).
func Traced(tb testing.TB) (*sql.DB, *Counter) {
	tb.Helper()

	cfg := clone(tb)
	counter := new(Counter)
	cfg.Tracer = counter

	return open(tb, cfg), counter
}

func clone(tb testing.TB) *pgx.ConnConfig {
	tb.Helper()

	state.mu.Lock()
	started, skip := state.started, state.skip
	adminURL, base := state.adminURL, state.baseCfg
	state.mu.Unlock()

	switch {
	case !started:
		tb.Fatal(ErrNotStarted)
	case skip != "":
		tb.Skip(skip)
	default:
	}

	name := "test_" + strconv.Itoa(os.Getpid()) + "_" +
		strconv.FormatInt(state.databases.Add(step), decimal)
	ctx := context.Background()

	admin, err := sql.Open(driverName, adminURL)
	if err != nil {
		tb.Fatalf("testdb: open admin database: %v", err)
	}

	tb.Cleanup(func() { _ = admin.Close() })

	_, err = admin.ExecContext(
		ctx,
		"CREATE DATABASE "+name+" TEMPLATE "+templateName,
	)
	if err != nil {
		tb.Fatalf("testdb: clone template: %v", err)
	}

	tb.Cleanup(func() {
		_, err := admin.ExecContext(ctx, "DROP DATABASE "+name+" WITH (FORCE)")
		if err != nil {
			tb.Errorf("testdb: drop %s: %v", name, err)
		}
	})

	cfg := base.Copy()
	cfg.Database = name

	return cfg
}

func open(tb testing.TB, cfg *pgx.ConnConfig) *sql.DB {
	tb.Helper()

	database := stdlib.OpenDB(*cfg)

	tb.Cleanup(func() { _ = database.Close() })

	return database
}
