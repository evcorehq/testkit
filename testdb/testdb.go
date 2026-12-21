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
// Without Docker, [Pool] skips the test. With TESTDB_REQUIRE_DOCKER=1 (set by
// make test-integration and CI), [Run] fails instead.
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
// one place that names the version.
const Image = "postgres:19"

// RequireDockerEnv is the environment variable that turns a missing Docker
// into a failure.
const RequireDockerEnv = "TESTDB_REQUIRE_DOCKER"

// ErrNotStarted is reported when [Pool] is called before [Run].
var ErrNotStarted = errors.New("testdb: Run was not called from TestMain")

// MigrateFunc applies the schema to an empty database. It receives the
// template database and must use the same migrations the program applies.
type MigrateFunc func(ctx context.Context, db *sql.DB) error

const (
	templateName = "testdb_template"
	startTimeout = 2 * time.Minute
)

var (
	state struct {
		sync.Mutex
		started  bool
		skip     string
		adminURL string
		baseCfg  *pgx.ConnConfig
	}
	counter atomic.Int64
)

// Run starts the container, migrates the template with migrate (nil for an
// empty schema), runs the tests and stops the container. It returns the exit
// code for os.Exit.
func Run(m *testing.M, migrate MigrateFunc) int {
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	defer cancel()

	container, err := start(ctx, migrate)
	if err != nil {
		if os.Getenv(RequireDockerEnv) == "1" {
			fmt.Fprintln(os.Stderr, "testdb:", err)

			return 1
		}

		state.Lock()
		state.started = true
		state.skip = "testdb: no Docker: " + err.Error()
		state.Unlock()

		return m.Run()
	}

	code := m.Run()

	if err := testcontainers.TerminateContainer(container); err != nil {
		fmt.Fprintln(os.Stderr, "testdb: stop container:", err)
	}

	return code
}

func start(ctx context.Context, migrate MigrateFunc) (container *postgres.PostgresContainer, err error) {
	defer func() {
		// Testcontainers panics when no Docker host can be found.
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("start container: %v", recovered)
		}
	}()

	container, err = postgres.Run(ctx, Image,
		postgres.WithDatabase("postgres"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(startTimeout),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("start container: %w", err)
	}

	adminURL, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = testcontainers.TerminateContainer(container)

		return nil, fmt.Errorf("connection string: %w", err)
	}

	if err := buildTemplate(ctx, adminURL, migrate); err != nil {
		_ = testcontainers.TerminateContainer(container)

		return nil, err
	}

	baseCfg, err := pgx.ParseConfig(adminURL)
	if err != nil {
		_ = testcontainers.TerminateContainer(container)

		return nil, fmt.Errorf("parse connection string: %w", err)
	}

	state.Lock()
	state.started = true
	state.adminURL = adminURL
	state.baseCfg = baseCfg
	state.Unlock()

	return container, nil
}

func buildTemplate(ctx context.Context, adminURL string, migrate MigrateFunc) error {
	admin, err := sql.Open("pgx", adminURL)
	if err != nil {
		return fmt.Errorf("open admin database: %w", err)
	}
	defer admin.Close()

	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+templateName); err != nil {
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
	defer template.Close()

	if err := migrate(ctx, template); err != nil {
		return fmt.Errorf("migrate template: %w", err)
	}

	return nil
}

// Pool returns a database cloned from the migrated template, for this test
// alone. The database is dropped when the test ends.
func Pool(t testing.TB) *sql.DB {
	t.Helper()

	cfg := clone(t)

	return open(t, cfg)
}

// Counter counts the statements sent on a [Traced] database.
type Counter struct {
	count atomic.Int64
}

// Count returns the number of statements sent so far.
func (c *Counter) Count() int64 { return c.count.Load() }

// Reset sets the count back to zero.
func (c *Counter) Reset() { c.count.Store(0) }

// TraceQueryStart implements pgx.QueryTracer.
func (c *Counter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	c.count.Add(1)

	return ctx
}

// TraceQueryEnd implements pgx.QueryTracer.
func (c *Counter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// Traced is [Pool] with a [Counter] of every statement sent, for query-count
// tests (no N+1).
func Traced(t testing.TB) (*sql.DB, *Counter) {
	t.Helper()

	cfg := clone(t)
	counter := &Counter{}
	cfg.Tracer = counter

	return open(t, cfg), counter
}

func clone(t testing.TB) *pgx.ConnConfig {
	t.Helper()

	state.Lock()
	started, skip, adminURL, base := state.started, state.skip, state.adminURL, state.baseCfg
	state.Unlock()

	switch {
	case !started:
		t.Fatal(ErrNotStarted)
	case skip != "":
		t.Skip(skip)
	}

	name := "test_" + strconv.Itoa(os.Getpid()) + "_" + strconv.FormatInt(counter.Add(1), 10)
	ctx := context.Background()

	admin, err := sql.Open("pgx", adminURL)
	if err != nil {
		t.Fatalf("testdb: open admin database: %v", err)
	}

	t.Cleanup(func() { _ = admin.Close() })

	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+name+" TEMPLATE "+templateName); err != nil {
		t.Fatalf("testdb: clone template: %v", err)
	}

	t.Cleanup(func() {
		if _, err := admin.ExecContext(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("testdb: drop %s: %v", name, err)
		}
	})

	cfg := base.Copy()
	cfg.Database = name

	return cfg
}

func open(t testing.TB, cfg *pgx.ConnConfig) *sql.DB {
	t.Helper()

	db := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = db.Close() })

	return db
}
