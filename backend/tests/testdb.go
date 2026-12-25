package tests

import (
	"context"
	"fmt"
	"log"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"saffronreal.estate/backend/internal/config"
	"saffronreal.estate/backend/internal/db"
)

var Ctx context.Context
var adminPool *pgxpool.Pool

func init() {
	err := run()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run() error {
	Ctx = context.Background()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("unable to load config: %v", err)
	}

	adminPool, err = pgxpool.New(Ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("unable to create admin pool: %w", err)
	}

	return nil
}

func newDatabaseName() string {
	newUUID := uuid.New()
	return "test_" + strings.ReplaceAll(newUUID.String(), "-", "")
}

func NewTestDB(t *testing.T) *pgxpool.Pool {
	testPool, err := db.PoolWithName(Ctx, adminPool, newDatabaseName())
	if err != nil {
		log.Fatalf("unable to retrieve database main database: %v", err)
	}

	err = db.RunMigrations(testPool)
	if err != nil {
		log.Fatalf("unable to migrate database: %v", err)
	}

	t.Cleanup(func() {
		defer deleteTestDB(testPool)
	})

	return testPool
}

func deleteTestDB(pool *pgxpool.Pool) {
	name := pool.Config().ConnConfig.Database
	pool.Close()

	query := "DROP DATABASE " + pgx.Identifier{name}.Sanitize()
	_, err := adminPool.Exec(Ctx, query)
	if err != nil {
		log.Fatalf("unable to delete test database: %v", err)
	}
}
