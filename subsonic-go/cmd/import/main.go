// Package main is the entrypoint for the import/bootstrap CLI tool.
//
// This tool initializes a fresh Subsonic Go server by:
//   - Running database migrations
//   - Creating bootstrap data (admin user, media folders, transcodings)
//   - Scanning the media library and importing it into the database
//
// Usage:
//
//	import --help
//	import bootstrap                    # Bootstrap database only
//	import scan                         # Scan media library only
//	import run                          # Bootstrap + scan (full setup)
//	import status                       # Check scan status
//
// Environment Variables:
//
//	DB_HOST         - PostgreSQL host (default: localhost)
//	DB_PORT         - PostgreSQL port (default: 5432)
//	DB_NAME         - PostgreSQL database name (default: subsonic)
//	DB_USER         - PostgreSQL user (default: subsonic)
//	DB_PASSWORD     - PostgreSQL password (required)
//	MEDIA_PATHS     - Comma-separated list of media paths (required for scan)
//
// Restart Safety:
//
// The import tool is restart-safe. If interrupted during scanning, it can be
// safely re-run and will continue from where it left off without data corruption.
// Each scan creates a job record in scan_jobs table, and file processing uses
// idempotent upserts.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/legend/subsonic-go/internal/config"
	"github.com/legend/subsonic-go/internal/db"
	"github.com/legend/subsonic-go/internal/importer"
)

var (
	showHelp         bool
	showVersion      bool
	skipMigrate      bool
	scanOnly         bool
	bootstrapOnly    bool
	statusOnly       bool
	forceRestart     bool
	progressInterval time.Duration
)

func init() {
	flag.BoolVar(&showHelp, "help", false, "Show help message")
	flag.BoolVar(&showHelp, "h", false, "Show help message")
	flag.BoolVar(&showVersion, "version", false, "Show version")
	flag.BoolVar(&skipMigrate, "skip-migrate", false, "Skip database migration")
	flag.BoolVar(&scanOnly, "scan", false, "Scan media library only (skip bootstrap)")
	flag.BoolVar(&bootstrapOnly, "bootstrap", false, "Bootstrap database only (skip scan)")
	flag.BoolVar(&statusOnly, "status", false, "Check scan status only")
	flag.BoolVar(&forceRestart, "force", false, "Force restart (cancel any running scan)")
	flag.DurationVar(&progressInterval, "progress", 5*time.Second, "Progress reporting interval")
}

const version = "1.0.0"

func main() {
	flag.Parse()

	if showHelp {
		printHelp()
		os.Exit(0)
	}

	if showVersion {
		fmt.Printf("subsonic-import version %s\n", version)
		os.Exit(0)
	}

	// Load configuration
	configPath := os.Getenv("SUBSONIC_CONFIG")
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// Validate database configuration
	if err := cfg.Database.Validate(); err != nil {
		log.Fatalf("database configuration error: %v", err)
	}

	// For status check, we don't need media paths
	if !statusOnly {
		if len(cfg.Storage.MediaPaths) == 0 {
			log.Fatal("no media paths configured - set MEDIA_PATHS environment variable")
		}
	}

	// Set up context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Printf("received signal %v, shutting down...", sig)
		cancel()
	}()

	// Connect to database
	log.Printf("connecting to database %s:%d/%s...", cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)
	pool, err := db.Connect(ctx, cfg.Database.DSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Verify database connection
	if err := pool.HealthCheck(ctx); err != nil {
		log.Fatalf("database health check failed: %v", err)
	}
	log.Println("database connection established")

	// Run migrations (unless skipped)
	if !skipMigrate {
		log.Println("running database migrations...")
		version, err := pool.MigrationStatus(ctx)
		if err != nil {
			log.Fatalf("failed to check migration status: %v", err)
		}
		if version > 0 {
			log.Printf("current schema version: %d", version)
		}

		if err := pool.Migrate(ctx); err != nil {
			log.Fatalf("migration failed: %v", err)
		}
		log.Println("migrations complete")
	} else {
		log.Println("skipping migrations")
	}

	// Create importer
	imp := importer.New(pool.Pool, cfg)

	// Handle status-only mode
	if statusOnly {
		checkStatus(ctx, imp)
		os.Exit(0)
	}

	// Handle force restart
	if forceRestart {
		log.Println("cancelling any incomplete scans...")
		if err := imp.CleanupIncompleteScans(ctx); err != nil {
			log.Printf("warning: failed to cleanup incomplete scans: %v", err)
		}
	}

	// Default: run both bootstrap and scan unless specific flags are set
	runBootstrap := !scanOnly
	runScan := !bootstrapOnly

	// Run bootstrap
	if runBootstrap {
		log.Println("=" + stringsRepeat("=", 60))
		log.Println("BOOTSTRAP PHASE")
		log.Println("=" + stringsRepeat("=", 60))

		if err := imp.Bootstrap(ctx); err != nil {
			log.Fatalf("bootstrap failed: %v", err)
		}
	}

	// Run scan
	if runScan {
		log.Println()
		log.Println("=" + stringsRepeat("=", 60))
		log.Println("SCAN PHASE")
		log.Println("=" + stringsRepeat("=", 60))

		// Check for resumable scan
		canResume, jobID, err := imp.CanResume(ctx)
		if err != nil {
			log.Printf("warning: failed to check resume status: %v", err)
		} else if canResume {
			log.Printf("resuming interrupted scan (job ID: %d)", jobID)
		}

		if err := imp.ScanLibrary(ctx); err != nil {
			log.Fatalf("scan failed: %v", err)
		}
	}

	log.Println()
	log.Println("=" + stringsRepeat("=", 60))
	log.Println("IMPORT COMPLETE!")
	log.Println("=" + stringsRepeat("=", 60))
	log.Println()
	log.Println("Default credentials:")
	log.Println("  Username: admin")
	log.Println("  Password: admin")
	log.Println()
	log.Println("IMPORTANT: Change the admin password on first login!")
}

func checkStatus(ctx context.Context, imp *importer.Importer) {
	isScanning, count, err := imp.GetScanStatus(ctx)
	if err != nil {
		log.Fatalf("failed to get scan status: %v", err)
	}

	if isScanning {
		fmt.Printf("Status: SCANNING\nFiles scanned: %d\n", count)
		os.Exit(0)
	}

	fmt.Println("Status: IDLE")
	fmt.Println("No scan in progress.")

	// Check for bootstrapped state
	// This is indicated by existence of admin user
	fmt.Println()
	fmt.Println("Use 'import run' to start a full bootstrap + scan.")
}

func printHelp() {
	fmt.Println(`subsonic-import - Bootstrap and import tool for Subsonic Go

USAGE:
    import [OPTIONS] [COMMAND]

COMMANDS:
    (default)    Run bootstrap + scan (full setup)
    bootstrap    Bootstrap database only (skip scan)
    scan         Scan media library only (skip bootstrap)
    status       Check scan status

OPTIONS:
    -h, --help          Show this help message
    --version           Show version
    --skip-migrate      Skip database migration
    --force             Force restart (cancel any running scan)
    --progress DUR      Progress reporting interval (default: 5s)

ENVIRONMENT VARIABLES:
    DB_HOST             PostgreSQL host (default: localhost)
    DB_PORT             PostgreSQL port (default: 5432)
    DB_NAME             PostgreSQL database name (default: subsonic)
    DB_USER             PostgreSQL user (default: subsonic)
    DB_PASSWORD         PostgreSQL password (required)
    MEDIA_PATHS         Comma-separated list of media paths

EXAMPLES:
    # Full bootstrap and scan
    import run

    # Bootstrap database only
    import bootstrap

    # Scan media library only
    import scan

    # Check scan status
    import status

    # Force restart an interrupted scan
    import --force scan

RESTART SAFETY:
    The import tool is restart-safe. If interrupted during scanning,
    run the same command again to resume without data corruption.

DEFAULT CREDENTIALS:
    Username: admin
    Password: admin

    IMPORTANT: Change the admin password on first login!`)
}

func stringsRepeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}
