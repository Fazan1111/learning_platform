package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"aipath/backend/config"
	"aipath/backend/migrations"
	"aipath/backend/pkg/db"
)

func main() {
	if err := run(); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations applied")
}

func run() error {
	if len(os.Args) > 2 || (len(os.Args) == 2 && os.Args[1] != "up") {
		return errors.New("usage: migration [up]")
	}

	database, err := config.LoadMigrationDatabase()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	pool, err := db.OpenPool(ctx, database)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := migrations.Apply(ctx, pool); err != nil {
		return err
	}
	role := os.Getenv("DB_USERNAME")
	if err := migrations.GrantCatalogRead(ctx, pool, role); err != nil {
		return err
	}
	return migrations.GrantAuthAccess(ctx, pool, role)
}
