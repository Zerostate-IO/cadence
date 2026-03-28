// Package db provides database connection management and migration utilities.
//
// This package handles:
//   - PostgreSQL connection pool management using pgx
//   - Schema migration execution using golang-migrate
//   - Database health checking
//
// Connection Management:
// The package provides a Connect function that establishes a connection pool
// with sensible defaults for the Subsonic workload. The pool is configured
// with appropriate connection limits and timeouts.
//
// Migration Management:
// The package uses golang-migrate for database migrations. Migrations are embedded
// at compile time from the db/migrations directory and can be applied using
// the Migrate function or the dedicated migrate command.
//
// Usage:
//
//	db, err := db.Connect(ctx, "postgres://user:pass@localhost:5432/subsonic?sslmode=disable")
//	if err != nil {
//	    log.Fatalf("failed to connect: %v", err)
//	}
//	defer db.Close()
//
//	if err := db.Migrate(context.Background()); err != nil {
//	    log.Fatalf("failed to migrate: %v", err)
//	}
package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	dbmigrations "github.com/legend/subsonic-go/db/migrations"
)

// Pool wraps a pgx connection pool with additional functionality.
type Pool struct {
	*pgxpool.Pool
	dsn string
}

// Default connection pool settings.
const (
	DefaultMaxOpenConns    = 25
	DefaultMaxIdleConns    = 5
	DefaultConnMaxLifetime = 30 * time.Minute
	DefaultConnMaxIdleTime = 5 * time.Minute
)

// Connect establishes a connection pool to PostgreSQL with the given DSN.
// The pool is configured with sensible defaults for the Subsonic workload.
//
// The caller is responsible for calling Close() on the returned Pool
// when done to release resources.
//
// DSN format: postgres://user:password@host:port/database?sslmode=disable
func Connect(ctx context.Context, dsn string) (*Pool, error) {
	if dsn == "" {
		return nil, fmt.Errorf("database DSN is required")
	}

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database DSN: %w", err)
	}

	// Apply default pool settings
	poolConfig.MaxConns = int32(DefaultMaxOpenConns)
	poolConfig.MinConns = int32(DefaultMaxIdleConns)
	poolConfig.MaxConnLifetime = DefaultConnMaxLifetime
	poolConfig.MaxConnIdleTime = DefaultConnMaxIdleTime
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	// Create the pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Verify the connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Pool{
		Pool: pool,
		dsn:  dsn,
	}, nil
}

// Close releases the connection pool resources.
func (p *Pool) Close() {
	if p.Pool != nil {
		p.Pool.Close()
	}
}

// newMigrate creates a migrate instance with the embedded filesystem source.
func (p *Pool) newMigrate() (*migrate.Migrate, error) {
	// Create source from embedded migrations
	source, err := iofs.New(dbmigrations.FS, ".")
	if err != nil {
		return nil, fmt.Errorf("failed to create migration source: %w", err)
	}

	// Get database/sql DB for golang-migrate
	sqlDB, err := p.sqlDB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	// Create postgres driver instance from the sql.DB
	driver, err := postgres.WithInstance(sqlDB, &postgres.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to create postgres driver: %w", err)
	}

	// Create migrate instance with source and database instances
	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		return nil, fmt.Errorf("failed to create migrate instance: %w", err)
	}

	return m, nil
}

// Migrate applies all pending migrations from the embedded filesystem.
// Migrations are applied in order based on their filename version numbers.
//
// The migration framework (golang-migrate) tracks applied migrations in a
// schema_migrations table and will not reapply completed migrations.
//
// If the database is empty, this will apply the baseline schema.
// If migrations fail partway through, golang-migrate tracks the dirty state
// and will refuse further migrations until resolved.
func (p *Pool) Migrate(ctx context.Context) error {
	m, err := p.newMigrate()
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

// MigrateTo applies migrations up to (and including) the target version.
// Use this to roll forward to a specific version rather than to the latest.
func (p *Pool) MigrateTo(ctx context.Context, targetVersion int64) error {
	m, err := p.newMigrate()
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Migrate(uint(targetVersion)); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations to version %d: %w", targetVersion, err)
	}

	return nil
}

// MigrateDown rolls back all migrations.
// Use with caution in production environments.
func (p *Pool) MigrateDown(ctx context.Context) error {
	m, err := p.newMigrate()
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Down(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to roll back migrations: %w", err)
	}

	return nil
}

// MigrationStatus returns the current migration version.
func (p *Pool) MigrationStatus(ctx context.Context) (int64, error) {
	m, err := p.newMigrate()
	if err != nil {
		return 0, err
	}
	defer m.Close()

	version, dirty, err := m.Version()
	if err != nil {
		if err == migrate.ErrNilVersion {
			return 0, nil // No migrations applied yet
		}
		return 0, fmt.Errorf("failed to get migration version: %w", err)
	}

	if dirty {
		return int64(version), fmt.Errorf("database is in dirty state at version %d", version)
	}

	return int64(version), nil
}

// HealthCheck verifies that the database connection is healthy.
// This is suitable for use in health check endpoints.
func (p *Pool) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := p.Ping(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	return nil
}

// sqlDB returns a *sql.DB backed by pgx for compatibility with libraries
// that require database/sql.
func (p *Pool) sqlDB() (*sql.DB, error) {
	db, err := sql.Open("pgx", p.dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool for migration operations
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}
