//go:build !unit && !functional

package testdb_test

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/evcorehq/testkit/testdb"
)

const (
	parallelTests = 8
	writers       = 12
	inserts       = 3
	oneRow        = 1
	oneWinner     = 1
	noWins        = 0
	insertThing   = "INSERT INTO thing (id) VALUES ($1)"
	countThings   = "SELECT count(*) FROM thing"
)

// TestPool_IsolatesTests runs many tests at once on one table: each sees
// only its own row, because each has its own clone of the template.
func TestPool_IsolatesTests(t *testing.T) {
	t.Parallel()

	for id := range parallelTests {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			insertAndCountOne(t, id)
		})
	}
}

func insertAndCountOne(t *testing.T, thingID int) {
	t.Helper()

	database := testdb.Pool(t)
	ctx := context.Background()

	_, err := database.ExecContext(ctx, insertThing, thingID)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	var count int

	err = database.QueryRowContext(ctx, countThings).Scan(&count)
	if err != nil {
		t.Fatalf("count: %v", err)
	}

	if count != oneRow {
		t.Fatalf("rows = %d; want 1", count)
	}
}

func TestPool_ConcurrentWritersOneWinner(t *testing.T) {
	t.Parallel()

	database := testdb.Pool(t)

	results := make(chan error, writers)

	var group sync.WaitGroup
	for range writers {
		group.Go(func() {
			_, err := database.ExecContext(
				context.Background(),
				insertThing,
				oneRow,
			)
			results <- err
		})
	}

	group.Wait()
	close(results)

	wins := noWins

	for err := range results {
		if err == nil {
			wins++
		}
	}

	if wins != oneWinner {
		t.Fatalf("winners = %d; want 1", wins)
	}
}

func TestTraced_CountsStatements(t *testing.T) {
	t.Parallel()

	database, counter := testdb.Traced(t)
	ctx := context.Background()

	err := database.PingContext(ctx)
	if err != nil {
		t.Fatalf("ping: %v", err)
	}

	counter.Reset()

	for id := range inserts {
		_, err := database.ExecContext(ctx, insertThing, id)
		if err != nil {
			t.Fatalf("insert: %v", err)
		}
	}

	got := counter.Count()
	if got != inserts {
		t.Fatalf("Count = %d; want 3", got)
	}
}

// A migration that fails is a bug, not a missing Docker: the test binary fails
// also when Docker is not required.
func TestRun_FailsOnABrokenMigration(t *testing.T) {
	t.Parallel()

	// Without Docker no migration runs: Pool then skips this test.
	testdb.Pool(t)

	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	//nolint:gosec // The command is this test binary.
	command := exec.CommandContext(
		t.Context(), binary, "-test.run=^TestPool_IsolatesTests$",
	)

	command.Env = append(os.Environ(),
		brokenEnv+"=1", testdb.RequireDockerEnv+"=",
	)

	output, err := command.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "migrate template") {
		t.Errorf("error %v and output %q, want a failure that names the "+
			"migration", err, output)
	}
}
