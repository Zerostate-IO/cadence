// Package main is the entrypoint for media-service, the media streaming and transcoding server.
//
// media-service owns:
//   - Direct file streaming (range requests, byte serving)
//   - Download operations
//   - Cover art delivery
//   - Transcoding orchestration (audio/video conversion via external tools)
//   - HLS segment generation and serving
//   - Video playback paths
//
// media-service receives authenticated requests from core-app via internal HTTP calls
// and does NOT access the database directly for user/auth validation.
//
// See docs/adr/0002-service-boundaries.md for ownership rationale.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/legend/subsonic-go/internal/config"
	"github.com/legend/subsonic-go/internal/db"
	"github.com/legend/subsonic-go/internal/mediaservice/authctx"
	"github.com/legend/subsonic-go/internal/mediaservice/hls"
	mediahttp "github.com/legend/subsonic-go/internal/mediaservice/http"
	"github.com/legend/subsonic-go/internal/mediaservice/lookup"
	"github.com/legend/subsonic-go/internal/mediaservice/transcode"
	"github.com/legend/subsonic-go/internal/mediaservice/video"
	"github.com/legend/subsonic-go/internal/repo"
)

func main() {
	log.Println("subsonic-go media-service starting...")

	// Load configuration
	configPath := os.Getenv("SUBSONIC_CONFIG")
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// Validate configuration
	if err := cfg.Database.Validate(); err != nil {
		log.Fatalf("configuration validation failed: %v", err)
	}

	log.Printf("configuration loaded: database=%s:%d/%s, listen=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.Name, cfg.MediaService.ListenAddr)

	// Connect to database
	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.Database.DSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("database connection established")

	// Set up HTTP mux with health endpoint
	mux := http.NewServeMux()

	// Health check endpoint (no auth required)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy","service":"media-service"}`)
	})

	// Readiness check endpoint (no auth required)
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.HealthCheck(ctx); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, `{"status":"unhealthy","error":"%s"}`, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ready","service":"media-service"}`)
	})

	// Create repositories
	mediaFileRepo := repo.NewMediaFileRepository(pool.Pool)
	albumRepo := repo.NewAlbumRepository(pool.Pool)
	artistRepo := repo.NewArtistRepository(pool.Pool)

	// Create lookup adapters
	mediaLookup := lookup.NewMediaLookupAdapter(mediaFileRepo)
	coverArtLookup := lookup.NewCoverArtLookupAdapter(mediaFileRepo, albumRepo, artistRepo)

	// Register internal streaming endpoints with auth enforcement
	// RequireAuth ensures the internal auth headers from core-app are present
	registerInternalHandlers(mux, mediaLookup, coverArtLookup)

	log.Printf("media-service listening on %s", cfg.MediaService.ListenAddr)
	if err := http.ListenAndServe(cfg.MediaService.ListenAddr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

// registerInternalHandlers registers the internal HTTP endpoints for media-service.
// All internal endpoints require auth context headers from core-app.
func registerInternalHandlers(
	mux *http.ServeMux,
	mediaLookup *lookup.MediaLookupAdapter,
	coverArtLookup *lookup.CoverArtLookupAdapter,
) {
	// Stream handler - serves media files with range request support
	streamHandler := mediahttp.NewStreamHandler(mediaLookup)
	mux.Handle("/internal/stream", authctx.RequireAuth(
		authctx.Middleware(streamHandler),
	))

	// Download handler - serves media files as downloads
	downloadHandler := mediahttp.NewDownloadHandler(mediaLookup)
	mux.Handle("/internal/download", authctx.RequireAuth(
		authctx.Middleware(downloadHandler),
	))

	// Cover art handler - serves cover art images
	coverArtHandler := mediahttp.NewCoverArtHandler(coverArtLookup)
	mux.Handle("/internal/coverArt", authctx.RequireAuth(
		authctx.Middleware(coverArtHandler),
	))

	// Create transcode orchestrator for HLS and video streaming
	transcodeConfig := transcode.DefaultConfig()
	orchestrator := transcode.NewOrchestrator(transcodeConfig)

	// HLS handlers - playlist and segment generation
	hlsConfig := hls.DefaultConfig()
	hls.RegisterHLSHandlers(mux, mediaLookup, orchestrator, hlsConfig)

	// Video handlers - streaming and transcoding
	video.RegisterVideoHandlers(mux, mediaLookup, orchestrator)

	log.Println("registered internal endpoints: /internal/stream, /internal/download, /internal/coverArt, /internal/hls/*, /internal/video/*, /internal/transcode")
}
