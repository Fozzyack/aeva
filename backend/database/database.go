package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/Fozzyack/m/migrations"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Open returns a PostgreSQL pool using DATABASE_URL or standard PG* variables.
func Open() (*sql.DB, error) {
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

// MigrateFS applies pending migrations without closing the caller's pool.
func MigrateFS(db *sql.DB, migrationFS fs.FS) (*sql.DB, error) {
	if db == nil {
		return nil, fmt.Errorf("migrate database: database is nil")
	}
	if migrationFS == nil {
		return nil, fmt.Errorf("migrate database: migration filesystem is nil")
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrationFS)
	if err != nil {
		return nil, fmt.Errorf("initialize migrations: %w", err)
	}
	if _, err := provider.Up(context.Background()); err != nil {
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	return db, nil
}

// Migrate applies the embedded SQL migrations.
func Migrate(db *sql.DB) (*sql.DB, error) {
	return MigrateFS(db, migrations.FS)
}
