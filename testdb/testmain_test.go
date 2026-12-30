package testdb_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"

	"github.com/evcorehq/testkit/testdb"
)

// brokenEnv makes the migration of this test binary fail.
const brokenEnv = "TESTDB_TEST_BROKEN_MIGRATION"

func TestMain(m *testing.M) {
	os.Exit(testdb.Run(m, func(ctx context.Context, database *sql.DB) error {
		statement := "CREATE TABLE thing (id int PRIMARY KEY)"
		if os.Getenv(brokenEnv) != "" {
			statement = "CREATE TABEL thing"
		}

		_, err := database.ExecContext(ctx, statement)
		if err != nil {
			return fmt.Errorf("create table: %w", err)
		}

		return nil
	}))
}
