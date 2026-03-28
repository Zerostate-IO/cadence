// Package migrations provides embedded database migration files.
//
// This package contains SQL migration files that are compiled into the
// binary for single-binary deployment. The migrations can be accessed
// via the FS variable for use with goose.
//
// Usage:
//
//	import "github.com/legend/subsonic-go/db/migrations"
//
//	// Configure goose to use the embedded migrations
//	goose.SetBaseFS(migrations.FS)
//	goose.SetDialect("postgres")
//
//	// Run migrations
//	goose.Up(sqlDB, ".")
package migrations

import (
	"embed"
	"io/fs"
)

// sqlFiles holds the embedded migration SQL files from this directory.
//
//go:embed *.sql
var sqlFiles embed.FS

// FS is the filesystem containing all migration SQL files, rooted at
// the migrations directory for use with goose.SetBaseFS().
var FS fs.FS

func init() {
	var err error
	FS, err = fs.Sub(&sqlFiles, ".")
	if err != nil {
		panic("migrations: failed to create migrations filesystem: " + err.Error())
	}
}
