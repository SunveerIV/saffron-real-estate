package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"saffronreal.estate/backend/internal/app"
	"saffronreal.estate/backend/internal/config"
	"saffronreal.estate/backend/internal/db"
)

func main() {
	err := run()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run() error {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("unable to load config: %v", err)
	}

	adminPool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("unable to create admin pool: %w", err)
	}
	defer adminPool.Close()

	mainPool, err := db.PoolWithName(ctx, adminPool, cfg.MainDatabaseName)
	if err != nil {
		return fmt.Errorf("unable to retrieve database main database: %v", err)
	}
	defer mainPool.Close()

	err = db.RunMigrations(mainPool)
	if err != nil {
		return fmt.Errorf("unable to migrate database: %v", err)
	}

	handler, err := app.New(mainPool)
	if err != nil {
		return fmt.Errorf("unable to create handler: %v", err)
	}

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("HTTP server listening on %s", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	return <-serverErrors
}
