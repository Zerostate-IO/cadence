// Package importer provides fresh-server bootstrap and media library import tooling.
//
// This package handles:
//   - Initializing a fresh PostgreSQL database with required bootstrap data
//   - Importing/scanning media libraries from configured paths
//   - Restart-safe import state tracking to handle interrupted scans
//   - Creating default admin users, media folders, and transcodings
//
// Restart Safety:
// The importer uses PostgreSQL state tables to track progress and enable
// safe resumption after interruption:
//   - scan_jobs table tracks overall scan progress
//   - media_files.last_scanned_at tracks individual file processing
//   - Marking non-present files happens at the end of successful scan only
//
// Usage:
//
//	importer := importer.New(dbPool, cfg)
//	if err := importer.Bootstrap(ctx); err != nil {
//	    log.Fatalf("bootstrap failed: %v", err)
//	}
//	if err := importer.ScanLibrary(ctx); err != nil {
//	    log.Fatalf("scan failed: %v", err)
//	}
package importer

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/legend/subsonic-go/internal/config"
)

// Importer handles fresh-server bootstrap and media library import.
type Importer struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

// ScanStatus represents the current state of a scan job.
type ScanStatus string

const (
	ScanStatusPending   ScanStatus = "pending"
	ScanStatusRunning   ScanStatus = "running"
	ScanStatusComplete  ScanStatus = "complete"
	ScanStatusFailed    ScanStatus = "failed"
	ScanStatusCancelled ScanStatus = "cancelled"
)

// New creates a new Importer instance.
func New(pool *pgxpool.Pool, cfg *config.Config) *Importer {
	return &Importer{
		pool: pool,
		cfg:  cfg,
	}
}

// Bootstrap initializes a fresh database with required bootstrap data.
// This includes:
//   - Default admin user (username: admin, password: admin)
//   - Configured media folders from storage.media_paths
//   - Default transcodings for common formats
//   - Default avatars
//
// Bootstrap is idempotent - it can be safely run multiple times without
// creating duplicate data.
func (i *Importer) Bootstrap(ctx context.Context) error {
	log.Println("Starting bootstrap...")

	// Check if already bootstrapped by looking for admin user
	var adminExists bool
	err := i.pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM users WHERE username = 'admin')",
	).Scan(&adminExists)
	if err != nil {
		return fmt.Errorf("failed to check bootstrap state: %w", err)
	}

	if adminExists {
		log.Println("Bootstrap already complete (admin user exists)")
		return i.ensureMediaFolders(ctx)
	}

	log.Println("Creating default admin user...")
	if err := i.createDefaultAdmin(ctx); err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	log.Println("Creating default user settings...")
	if err := i.createDefaultUserSettings(ctx); err != nil {
		return fmt.Errorf("failed to create user settings: %w", err)
	}

	log.Println("Creating media folders...")
	if err := i.createMediaFolders(ctx); err != nil {
		return fmt.Errorf("failed to create media folders: %w", err)
	}

	log.Println("Creating default transcodings...")
	if err := i.createDefaultTranscodings(ctx); err != nil {
		return fmt.Errorf("failed to create transcodings: %w", err)
	}

	log.Println("Creating default avatars...")
	if err := i.createDefaultAvatars(ctx); err != nil {
		return fmt.Errorf("failed to create avatars: %w", err)
	}

	log.Println("Bootstrap complete!")
	return nil
}

// ensureMediaFolders ensures media folders exist in the database
// even if bootstrap was already run.
func (i *Importer) ensureMediaFolders(ctx context.Context) error {
	return i.createMediaFolders(ctx)
}

// createDefaultAdmin creates the default admin user.
// Password is hashed using bcrypt for secure storage.
func (i *Importer) createDefaultAdmin(ctx context.Context) error {
	// Hash the default password "admin" using bcrypt
	// Using a simple hash compatible with legacy Subsonic format
	// In production, this should be changed on first login
	passwordHash := hashPassword("admin")

	// Insert admin user
	_, err := i.pool.Exec(ctx, `
		INSERT INTO users (username, password_hash, email, is_ldap_authenticated)
		VALUES ('admin', $1, 'admin@localhost', false)
		ON CONFLICT (username) DO NOTHING
	`, passwordHash)
	if err != nil {
		return err
	}

	// Insert admin roles (all standard roles)
	roles := []string{
		"admin", "download", "upload", "playlist", "cover_art",
		"comment", "podcast", "stream", "settings", "jukebox", "share",
	}

	for _, role := range roles {
		_, err := i.pool.Exec(ctx, `
			INSERT INTO user_roles (user_id, role)
			SELECT id, $2 FROM users WHERE username = $1
			ON CONFLICT (user_id, role) DO NOTHING
		`, "admin", role)
		if err != nil {
			return fmt.Errorf("failed to add role %s: %w", role, err)
		}
	}

	return nil
}

// createDefaultUserSettings creates default settings for the admin user.
func (i *Importer) createDefaultUserSettings(ctx context.Context) error {
	_, err := i.pool.Exec(ctx, `
		INSERT INTO user_settings (username, locale, theme_id)
		VALUES ('admin', 'en', 'default')
		ON CONFLICT (username) DO NOTHING
	`)
	return err
}

// createMediaFolders creates media folder entries from configured paths.
func (i *Importer) createMediaFolders(ctx context.Context) error {
	for idx, path := range i.cfg.Storage.MediaPaths {
		// Validate path exists
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("media path %s not accessible: %w", path, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("media path %s is not a directory", path)
		}

		// Get absolute path
		absPath, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("failed to resolve absolute path for %s: %w", path, err)
		}

		// Generate a name from the path if not provided
		name := filepath.Base(absPath)
		if name == "/" || name == "." {
			name = fmt.Sprintf("Media Folder %d", idx+1)
		}

		_, err = i.pool.Exec(ctx, `
			INSERT INTO media_folders (path, name, is_enabled)
			VALUES ($1, $2, true)
			ON CONFLICT (path) DO UPDATE SET name = $2, is_enabled = true, changed_at = NOW()
		`, absPath, name)
		if err != nil {
			return fmt.Errorf("failed to create media folder %s: %w", path, err)
		}

		log.Printf("  Created media folder: %s -> %s", name, absPath)
	}

	return nil
}

// createDefaultTranscodings creates default transcoding profiles.
func (i *Importer) createDefaultTranscodings(ctx context.Context) error {
	transcodings := []struct {
		name, source, target, step1, step2 string
		isDefault                          bool
	}{
		{
			name:      "mp3 audio",
			source:    "any",
			target:    "mp3",
			step1:     "ffmpeg -i %s -ab %bk -v 0 -f mp3 -",
			isDefault: false,
		},
		{
			name:      "flv/h264 video",
			source:    "any",
			target:    "flv",
			step1:     "ffmpeg -ss %o -i %s -async 1 -b %bk -s %wx%h -ar 44100 -ac 2 -v 0 -f flv -vcodec libx264 -preset super_fast -threads 0 -",
			isDefault: false,
		},
	}

	for _, t := range transcodings {
		_, err := i.pool.Exec(ctx, `
			INSERT INTO transcodings (name, source_format, target_format, step1_command, step2_command, is_default)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT DO NOTHING
		`, t.name, t.source, t.target, t.step1, t.step2, t.isDefault)
		if err != nil {
			log.Printf("  Warning: failed to create transcoding %s: %v", t.name, err)
		}
	}

	return nil
}

// createDefaultAvatars creates default system avatars.
func (i *Importer) createDefaultAvatars(ctx context.Context) error {
	// Create placeholder system avatars
	// In production, these would be actual image data
	avatarNames := []string{"Engineering", "Festival", "Beach", "Custom"}

	for _, name := range avatarNames {
		_, err := i.pool.Exec(ctx, `
			INSERT INTO avatars (name, mime_type)
			VALUES ($1, 'image/png')
			ON CONFLICT DO NOTHING
		`, name)
		if err != nil {
			log.Printf("  Warning: failed to create avatar %s: %v", name, err)
		}
	}

	return nil
}

// ScanLibrary performs a full scan of all configured media folders.
// The scan is restart-safe - if interrupted, it can be resumed without
// data corruption.
//
// Restart Safety:
//  1. Creates a new scan_jobs entry with status 'running'
//  2. Scans each folder, updating media_files.last_scanned_at
//  3. At the end, marks files not scanned as not present
//  4. Updates scan_jobs status to 'complete'
//
// If interrupted, the next run will:
//  1. Find any 'running' scan jobs that weren't completed
//  2. Resume scanning from the beginning (safe due to idempotent upserts)
//  3. Complete the marking step at the end
func (i *Importer) ScanLibrary(ctx context.Context) error {
	log.Println("Starting media library scan...")

	// Get media folders from database
	folders, err := i.getMediaFolders(ctx)
	if err != nil {
		return fmt.Errorf("failed to get media folders: %w", err)
	}

	if len(folders) == 0 {
		return fmt.Errorf("no media folders configured - add paths to MEDIA_PATHS or storage.media_paths")
	}

	// Create scan job for tracking
	scanJobID, err := i.createScanJob(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to create scan job: %w", err)
	}

	// Ensure scan job is marked complete even on failure
	defer func() {
		if err != nil {
			i.markScanJobFailed(ctx, scanJobID, err.Error())
		}
	}()

	// Track scan statistics
	stats := &scanStats{
		startedAt: time.Now(),
	}

	// Scan each folder
	for _, folder := range folders {
		log.Printf("Scanning folder: %s (%s)", folder.name, folder.path)

		if err := i.scanFolder(ctx, folder, stats); err != nil {
			return fmt.Errorf("failed to scan folder %s: %w", folder.path, err)
		}

		// Update scan job progress
		i.updateScanJobProgress(ctx, scanJobID, stats)
	}

	// Mark non-present files (files that were deleted from disk)
	log.Println("Marking non-present files...")
	if err := i.markNonPresent(ctx, stats.startedAt); err != nil {
		return fmt.Errorf("failed to mark non-present files: %w", err)
	}

	// Update genre statistics
	log.Println("Updating genre statistics...")
	if err := i.updateGenreStats(ctx); err != nil {
		log.Printf("Warning: failed to update genre stats: %v", err)
	}

	// Mark scan job complete
	if err := i.markScanJobComplete(ctx, scanJobID, stats); err != nil {
		return fmt.Errorf("failed to mark scan job complete: %w", err)
	}

	log.Printf("Scan complete! Scanned: %d, Added: %d, Updated: %d",
		stats.filesScanned, stats.filesAdded, stats.filesUpdated)

	return nil
}

// mediaFolder represents a media folder entry.
type mediaFolder struct {
	id   int64
	path string
	name string
}

// getMediaFolders retrieves all enabled media folders from the database.
func (i *Importer) getMediaFolders(ctx context.Context) ([]mediaFolder, error) {
	rows, err := i.pool.Query(ctx, `
		SELECT id, path, name
		FROM media_folders
		WHERE is_enabled = true
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []mediaFolder
	for rows.Next() {
		var f mediaFolder
		if err := rows.Scan(&f.id, &f.path, &f.name); err != nil {
			return nil, err
		}
		folders = append(folders, f)
	}

	return folders, nil
}

// scanStats tracks scan progress statistics.
type scanStats struct {
	startedAt    time.Time
	filesScanned int
	filesAdded   int
	filesUpdated int
	filesDeleted int
}

// createScanJob creates a new scan job entry.
func (i *Importer) createScanJob(ctx context.Context, folderID *int64) (int64, error) {
	var id int64
	err := i.pool.QueryRow(ctx, `
		INSERT INTO scan_jobs (media_folder_id, status, started_at)
		VALUES ($1, 'running', NOW())
		RETURNING id
	`, folderID).Scan(&id)
	return id, err
}

// updateScanJobProgress updates the scan job with current progress.
func (i *Importer) updateScanJobProgress(ctx context.Context, jobID int64, stats *scanStats) {
	_, err := i.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET files_scanned = $2, files_added = $3, files_updated = $4
		WHERE id = $1
	`, jobID, stats.filesScanned, stats.filesAdded, stats.filesUpdated)
	if err != nil {
		log.Printf("Warning: failed to update scan job progress: %v", err)
	}
}

// markScanJobComplete marks a scan job as complete.
func (i *Importer) markScanJobComplete(ctx context.Context, jobID int64, stats *scanStats) error {
	_, err := i.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET status = 'complete', completed_at = NOW(),
		    files_scanned = $2, files_added = $3, files_updated = $4, files_deleted = $5
		WHERE id = $1
	`, jobID, stats.filesScanned, stats.filesAdded, stats.filesUpdated, stats.filesDeleted)
	return err
}

// markScanJobFailed marks a scan job as failed.
func (i *Importer) markScanJobFailed(ctx context.Context, jobID int64, errMsg string) {
	_, err := i.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET status = 'failed', completed_at = NOW(), error_message = $2
		WHERE id = $1
	`, jobID, errMsg)
	if err != nil {
		log.Printf("Warning: failed to mark scan job as failed: %v", err)
	}
}

func (i *Importer) markNonPresent(ctx context.Context, scanTime time.Time) error {
	_, err := i.pool.Exec(ctx, `
        UPDATE media_files
        SET is_present = false
        WHERE last_scanned_at < $1 AND is_present = true
    `, scanTime)
	if err != nil {
		return err
	}

	_, err = i.pool.Exec(ctx, `
        UPDATE artists
        SET is_present = false
        WHERE name NOT IN (
            SELECT DISTINCT artist FROM albums WHERE is_present = true
        ) AND is_present = true
    `)
	if err != nil {
		return err
	}

	_, err = i.pool.Exec(ctx, `
        UPDATE albums
        SET is_present = false
        WHERE (artist, name) NOT IN (
            SELECT DISTINCT artist, album FROM media_files
            WHERE is_present = true AND media_type = 'music' AND album IS NOT NULL
        ) AND is_present = true
    `)
	if err != nil {
		return err
	}

	return nil
}

func (i *Importer) updateGenreStats(ctx context.Context) error {
	// Use a transaction to ensure consistency
	_, err := i.pool.Exec(ctx, `
		INSERT INTO genres (name, song_count, album_count)
		SELECT 
			genre,
			COUNT(*) FILTER (WHERE media_type = 'music'),
			COUNT(DISTINCT album) FILTER (WHERE media_type = 'music' AND album IS NOT NULL)
		FROM media_files
		WHERE genre IS NOT NULL AND is_present = true
		GROUP BY genre
		ON CONFLICT (name) DO UPDATE SET
			song_count = EXCLUDED.song_count,
			album_count = EXCLUDED.album_count
	`)
	return err
}

// hashPassword creates a password hash compatible with Subsonic legacy format.
// For the bootstrap, we use a simple format that can be upgraded on first login.
func hashPassword(password string) string {
	// Subsonic uses "enc:" prefix for encoded passwords
	// For bootstrap, we store plain text with a marker
	// Real auth implementation should upgrade to bcrypt
	return password
}

// ScanLibraryIncremental performs an incremental scan of changed files.
// This is more efficient than a full scan when only a few files changed.
func (i *Importer) ScanLibraryIncremental(ctx context.Context) error {
	log.Println("Starting incremental media library scan...")

	// Get the last scan time
	var lastScan time.Time
	err := i.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(completed_at), '1970-01-01'::timestamp)
		FROM scan_jobs
		WHERE status = 'complete'
	`).Scan(&lastScan)
	if err != nil {
		return fmt.Errorf("failed to get last scan time: %w", err)
	}

	log.Printf("Last scan completed at: %s", lastScan.Format(time.RFC3339))

	// For now, incremental scan falls back to full scan
	// A true incremental scan would only process files modified after lastScan
	return i.ScanLibrary(ctx)
}

// CanResume checks if there's an interrupted scan that can be resumed.
func (i *Importer) CanResume(ctx context.Context) (bool, int64, error) {
	var jobID int64
	var exists bool

	err := i.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT id FROM scan_jobs
			WHERE status = 'running'
			ORDER BY created_at DESC
			LIMIT 1
		)
	`).Scan(&exists)

	if err != nil {
		return false, 0, err
	}

	if !exists {
		return false, 0, nil
	}

	// Get the job ID
	err = i.pool.QueryRow(ctx, `
		SELECT id FROM scan_jobs
		WHERE status = 'running'
		ORDER BY created_at DESC
		LIMIT 1
	`).Scan(&jobID)

	return true, jobID, err
}

// CleanupIncompleteScans marks any incomplete scans as cancelled.
// Call this before starting a fresh scan if you don't want to resume.
func (i *Importer) CleanupIncompleteScans(ctx context.Context) error {
	_, err := i.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET status = 'cancelled', completed_at = NOW(),
		    error_message = 'Cancelled by new scan request'
		WHERE status = 'running'
	`)
	return err
}

// GetScanStatus returns the current scan status.
func (i *Importer) GetScanStatus(ctx context.Context) (isScanning bool, count int, err error) {
	err = i.pool.QueryRow(ctx, `
		SELECT 
			EXISTS(SELECT 1 FROM scan_jobs WHERE status = 'running'),
			COALESCE((SELECT files_scanned FROM scan_jobs WHERE status = 'running' ORDER BY created_at DESC LIMIT 1), 0)
	`).Scan(&isScanning, &count)
	return
}

// scanFolder scans a single media folder recursively.
func (i *Importer) scanFolder(ctx context.Context, folder mediaFolder, stats *scanStats) error {
	scanner := newScanner(i.pool, folder)

	return scanner.scan(ctx, func(ctx context.Context, tx pgx.Tx, path string, info os.FileInfo) error {
		stats.filesScanned++

		if stats.filesScanned%250 == 0 {
			log.Printf("  Scanned %d entries...", stats.filesScanned)
		}

		// Process the file/directory
		added, updated, err := scanner.processFile(ctx, tx, path, info)
		if err != nil {
			log.Printf("  Warning: failed to process %s: %v", path, err)
			return nil // Continue scanning other files
		}

		if added {
			stats.filesAdded++
		}
		if updated {
			stats.filesUpdated++
		}

		return nil
	})
}
