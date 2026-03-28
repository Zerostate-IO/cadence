// Package main is the entrypoint for core-app, the primary Subsonic API and web UI server.
//
// core-app owns:
//   - Subsonic REST API endpoints (browse, search, playlists, users, shares, bookmarks, admin)
//   - Modern web UI serving (React/TypeScript/Vite frontend)
//   - Authentication and authorization (legacy-compatible client auth + modern web sessions)
//   - Library metadata queries (delegates heavy scanning to worker via PostgreSQL state)
//   - Internal HTTP client calls to media-service for streaming operations
//
// See docs/adr/0002-service-boundaries.md for ownership rationale.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/legend/subsonic-go/internal/config"
)

func main() {
	log.Println("subsonic-go core-app starting...")

	// Load configuration
	configPath := os.Getenv("SUBSONIC_CONFIG")
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// Validate configuration (skip storage validation for core-app - it doesn't scan)
	if err := cfg.Database.Validate(); err != nil {
		log.Fatalf("configuration validation failed: %v", err)
	}

	log.Printf("configuration loaded: database=%s:%d/%s, listen=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.Name, cfg.CoreApp.ListenAddr)

	// Set up HTTP mux with health endpoint
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy","service":"core-app"}`)
	})

	// Readiness check endpoint (checks database connectivity)
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		// TODO: Add actual database health check when database package is implemented
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ready","service":"core-app"}`)
	})

	// TODO: Register Subsonic API handlers
	// TODO: Register modern web UI routes
	// TODO: Configure auth middleware (legacy + modern)

	log.Printf("core-app listening on %s", cfg.CoreApp.ListenAddr)
	if err := http.ListenAndServe(cfg.CoreApp.ListenAddr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
