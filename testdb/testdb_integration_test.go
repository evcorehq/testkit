//go:build !unit && !functional

package testdb_test

import (
	"context"
	"sync"
	"testing"

	"github.com/evcorehq/testkit/testdb"
)

// TestPool_IsolatesTests runs many tests at once on one table: each sees
// only its own row, because each has its own clone of the template.
func TestPool_IsolatesTests(t *testing.T) {
	t.Parallel()

	for id := range 8 {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			db := testdb.Pool(t)
			ctx := context.Background()

			if _, err := db.ExecContext(ctx, "INSERT INTO thing (id) VALUES ($1)", id); err != nil {
				t.Fatalf("insert: %v", err)
			}

			var count int
			if err := db.QueryRowContext(ctx, "SELECT count(*) FROM thing").Scan(&count); err != nil {
				t.Fatalf("count: %v", err)
			}

			if count != 1 {
				t.Fatalf("rows = %d; want 1", count)
			}
		})
	}
}

func TestPool_ConcurrentWritersOneWinner(t *testing.T) {
	t.Parallel()

	db := testdb.Pool(t)

	const writers = 12

	results := make(chan error, writers)

	var group sync.WaitGroup
	for range writers {
		group.Go(func() {
			_, err := db.ExecContext(context.Background(), "INSERT INTO thing (id) VALUES (1)")
			results <- err
		})
	}

	group.Wait()
	close(results)

	wins := 0

	for err := range results {
		if err == nil {
			wins++
		}
	}

	if wins != 1 {
		t.Fatalf("winners = %d; want 1", wins)
	}
}

func TestTraced_CountsStatements(t *testing.T) {
	t.Parallel()

	db, counter := testdb.Traced(t)
	ctx := context.Background()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}

	counter.Reset()

	for id := range 3 {
		if _, err := db.ExecContext(ctx, "INSERT INTO thing (id) VALUES ($1)", id); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}

	if got := counter.Count(); got != 3 {
		t.Fatalf("Count = %d; want 3", got)
	}
}
