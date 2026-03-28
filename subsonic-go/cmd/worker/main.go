// Package main is the entrypoint for worker, the background job processor.
//
// worker owns:
//   - Media library scanning and incremental refresh
//   - Metadata extraction and indexing
//   - Search index maintenance (PostgreSQL full-text + trigram)
//   - Cover art derivation and caching hooks
//   - Scheduled tasks (cleanup, statistics, etc.)
//   - Bootstrap/import continuation work
//
// worker communicates progress and state through PostgreSQL tables
// and does NOT expose HTTP endpoints (internal-only background processing).
//
// For container health checks, worker exposes a minimal HTTP health endpoint
// on a separate internal port (8082 by default).
//
// See docs/adr/0002-service-boundaries.md for ownership rationale.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/legend/subsonic-go/internal/config"
	"github.com/legend/subsonic-go/internal/db"
	"github.com/legend/subsonic-go/internal/importer"
	"github.com/legend/subsonic-go/internal/worker/jobs"
	"github.com/legend/subsonic-go/internal/worker/scan"
)

func main() {
	log.Println("subsonic-go worker starting...")

	// Load configuration
	configPath := os.Getenv("SUBSONIC_CONFIG")
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// Validate full configuration including storage paths
	if err := cfg.Validate(); err != nil {
		log.Fatalf("configuration validation failed: %v", err)
	}

	// Validate media paths explicitly - this is critical for worker
	if err := cfg.Storage.ValidateMediaPaths(); err != nil {
		log.Printf("FATAL: media path validation failed: %v", err)
		log.Printf("HINT: Check that media volumes are mounted correctly in docker-compose.yml")
		log.Printf("HINT: Verify MEDIA_PATHS environment variable or storage.media_paths in config")
		os.Exit(1)
	}

	log.Printf("configuration loaded: database=%s:%d/%s, media_paths=%v",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.Name, cfg.Storage.MediaPaths)
	log.Printf("scan interval: %s, concurrent scans: %d",
		cfg.Worker.ScanInterval, cfg.Worker.ConcurrentScans)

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
	dsn := cfg.Database.DSN()
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("database connection established")

	// Run migrations
	if err := pool.Migrate(ctx); err != nil {
		log.Fatalf("failed to run database migrations: %v", err)
	}
	log.Println("database migrations complete")

	// Run bootstrap to ensure required data exists
	imp := importer.New(pool.Pool, cfg)
	if err := imp.Bootstrap(ctx); err != nil {
		log.Fatalf("bootstrap failed: %v", err)
	}
	log.Println("bootstrap complete")

	// Create scanner and job manager
	scanner := scan.New(pool.Pool, cfg)
	jobManager := jobs.NewManager(pool.Pool)

	// Start internal health endpoint for container health checks
	go func() {
		mux := http.NewServeMux()

		// Health check endpoint
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			// Check database connection
			dbCtx, dbCancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer dbCancel()

			if err := pool.HealthCheck(dbCtx); err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				fmt.Fprintf(w, `{"status":"unhealthy","service":"worker","error":"database: %s"}`, err.Error())
				return
			}

			// Report scan status if available
			isScanning, filesScanned, _ := jobManager.GetScanStatus(r.Context())

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, `{"status":"healthy","service":"worker","scanning":%v,"files_scanned":%d}`,
				isScanning, filesScanned)
		})

		// Scan status endpoint (for other services to query)
		mux.HandleFunc("/scan/status", func(w http.ResponseWriter, r *http.Request) {
			isScanning, filesScanned, err := jobManager.GetScanStatus(r.Context())
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
				return
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"scanning":%v,"files_scanned":%d}`, isScanning, filesScanned)
		})

		log.Printf("worker health endpoint listening on %s", cfg.Worker.ListenAddr)
		if err := http.ListenAndServe(cfg.Worker.ListenAddr, mux); err != nil {
			log.Printf("health endpoint error: %v", err)
		}
	}()

	// Initial scan on startup if configured
	if cfg.Worker.FullScanOnStart {
		log.Println("performing initial scan on startup...")
		if _, err := scanner.FullScan(ctx); err != nil {
			log.Printf("initial scan failed: %v", err)
			// Don't exit - worker should keep running and retry
		}
	}

	// Start the scan scheduler
	go runScanScheduler(ctx, cfg, scanner, jobManager)

	log.Println("worker started successfully")

	// Wait for shutdown signal
	<-ctx.Done()
	log.Println("worker shutting down...")
}

// runScanScheduler runs the periodic scan scheduler.
func runScanScheduler(ctx context.Context, cfg *config.Config, scanner *scan.Scanner, jobManager *jobs.Manager) {
	if cfg.Worker.ScanInterval <= 0 {
		log.Println("scan interval not configured, skipping scheduled scans")
		return
	}

	ticker := time.NewTicker(cfg.Worker.ScanInterval)
	defer ticker.Stop()

	log.Printf("scheduled scans enabled: interval=%s", cfg.Worker.ScanInterval)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Check if a scan is already running
			isScanning, _, _ := jobManager.GetScanStatus(ctx)
			if isScanning {
				log.Println("skipping scheduled scan - scan already in progress")
				continue
			}

			// Run incremental scan for scheduled scans
			log.Println("starting scheduled incremental scan...")
			stats, err := scanner.IncrementalScan(ctx)
			if err != nil {
				log.Printf("scheduled incremental scan failed: %v", err)
				continue
			}

			log.Printf("scheduled scan complete: scanned=%d, added=%d, updated=%d, errors=%d",
				stats.FilesScanned, stats.FilesAdded, stats.FilesUpdated, len(stats.Errors))

			// Cleanup old scan job records (keep last 30 days)
			deleted, err := jobManager.CleanupOldScans(ctx, 30*24*time.Hour)
			if err != nil {
				log.Printf("warning: failed to cleanup old scan records: %v", err)
			} else if deleted > 0 {
				log.Printf("cleaned up %d old scan job records", deleted)
			}
		}
	}
}
