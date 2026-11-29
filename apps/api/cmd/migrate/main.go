package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jameshschuler/pouch/apps/api/migrations"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

const tableName = "pouch.pouch_migrations"

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("migrate failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	if _, err := db.ExecContext(ctx, "create schema if not exists pouch"); err != nil {
		return err
	}

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS,
		goose.WithTableName(tableName),
		goose.WithSessionLocker(locker),
	)
	if err != nil {
		return err
	}

	switch command {
	case "up":
		results, err := provider.Up(ctx)
		var partial *goose.PartialError
		if errors.As(err, &partial) {
			results = partial.Applied
			slog.Error("migration failed", "version", partial.Failed.Source.Version, "file", partial.Failed.Source.Path)
		}
		for _, r := range results {
			slog.Info("applied", "version", r.Source.Version, "file", r.Source.Path, "duration", r.Duration)
		}
		return err
	case "down":
		result, err := provider.Down(ctx)
		if err != nil {
			return err
		}
		slog.Info("rolled back", "version", result.Source.Version, "file", result.Source.Path)
		return nil
	case "reset":
		results, err := provider.DownTo(ctx, 0)
		for _, r := range results {
			if r.Error == nil {
				slog.Info("rolled back", "version", r.Source.Version, "file", r.Source.Path)
			}
		}
		return err
	case "status":
		statuses, err := provider.Status(ctx)
		for _, s := range statuses {
			applied := ""
			if s.State == goose.StateApplied {
				applied = s.AppliedAt.Format("2006-01-02 15:04:05")
			}
			fmt.Printf("%-8s %-30s %s\n", s.State, s.Source.Path, applied)
		}
		return err
	default:
		return fmt.Errorf("unknown command %q: use up, down, reset or status", command)
	}
}
