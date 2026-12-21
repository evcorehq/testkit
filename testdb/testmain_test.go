package testdb_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"

	"github.com/evcorehq/testkit/testdb"
)

func TestMain(m *testing.M) {
	os.Exit(testdb.Run(m, func(ctx context.Context, db *sql.DB) error {
		_, err := db.ExecContext(ctx, "CREATE TABLE thing (id int PRIMARY KEY)")
		if err != nil {
			return fmt.Errorf("create table: %w", err)
		}

		return nil
	}))
}
