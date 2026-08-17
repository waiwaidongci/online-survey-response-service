package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"survey-api/internal/config"
	"survey-api/internal/pkg/database"
	"survey-api/internal/pkg/migrate"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := migrate.Up(ctx, db, "migrations"); err != nil {
		fmt.Fprintf(os.Stderr, "run migrations: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("migrations applied")
}
