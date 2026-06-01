package database

import (
	"database/sql"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	if err := runMigrations(db); err != nil {
		slog.Error("Migration failed", "error", err)
		return nil, err
	}
	slog.Info("Database initialized", "path", dbPath)
	return db, nil
}
func runMigrations(db *sql.DB) error {
	migrationsDir := "migrations"
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		slog.Error("Cannot read migrations directory", "dir", migrationsDir, "error", err)
		return err
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		filePath := filepath.Join(migrationsDir, entry.Name())
		content, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}
		slog.Info("Applying migration", "file", entry.Name())
		if _, err := db.Exec(string(content)); err != nil {
			slog.Error("Migration failed", "file", entry.Name(), "error", err)
			return err
		}
		slog.Info("Migration applied", "file", entry.Name())
	}
	return nil
}
