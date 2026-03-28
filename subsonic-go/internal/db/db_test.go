package db

import (
	"database/sql"
	"testing"
)

func TestPgxDriverRegistered(t *testing.T) {
	// Verify that the pgx driver is registered with database/sql
	// This test ensures the blank import of pgx/stdlib is present
	drivers := sql.Drivers()
	found := false
	for _, d := range drivers {
		if d == "pgx" {
			found = true
			break
		}
	}
	if !found {
		t.Error("pgx driver not registered - ensure blank import of github.com/jackc/pgx/v5/stdlib")
	}
}
