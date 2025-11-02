package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"

	"github.com/jmoiron/sqlx"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// RunMigrations executes embedded SQL migration files in lexical order.
func RunMigrations(ctx context.Context, database *sqlx.DB) error {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	tx, err := database.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start migration transaction: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	for _, name := range names {
		content, readErr := fs.ReadFile(migrationFiles, fmt.Sprintf("migrations/%s", name))
		if readErr != nil {
			err = fmt.Errorf("read migration %s: %w", name, readErr)
			return err
		}
		if _, execErr := tx.ExecContext(ctx, string(content)); execErr != nil {
			err = fmt.Errorf("execute migration %s: %w", name, execErr)
			return err
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit migrations: %w", err)
	}

	return nil
}
