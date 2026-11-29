package main

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"aipath/backend/config"
	"aipath/backend/internal/catalog/importer"
	"aipath/backend/pkg/db"
)

func main() {
	root := flag.String("content", "../content", "directory containing catalog.yaml")
	apply := flag.Bool("apply", false, "write the validated catalog to PostgreSQL")
	flag.Parse()

	if err := run(*root, *apply); err != nil {
		slog.Error("catalog import failed", "error", err)
		os.Exit(1)
	}
}

func run(root string, apply bool) error {
	manifest, err := importer.Load(root)
	if err != nil {
		return err
	}
	if !apply {
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"mode": "dry-run", "upserts": manifest.Counts()})
	}

	settings, err := config.LoadMigrationDatabase()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	orm, pool, err := db.Open(ctx, settings)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := manifest.Apply(ctx, orm); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"mode": "applied", "upserts": manifest.Counts()})
}
