// Package scan implements media library scanning for the worker.
//
// This package handles:
//   - Full library scans with restart-safety
//   - Incremental scans with change detection
//   - Media file metadata extraction
//   - Corrupt file handling and logging
//
// Restart Safety:
// The scan uses PostgreSQL state tables to track progress:
//   - scan_jobs table tracks overall scan progress
//   - media_files.last_scanned_at tracks individual file processing
//   - Marking non-present files happens at the end of successful scan only
//
// Worker Ownership:
// This package is owned by the worker service. The core-app should NOT
// perform heavy scan work inline - it should request scans via the
// scan_jobs table and let the worker process them.
package scan

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/legend/subsonic-go/internal/config"
)

// ScanType indicates the type of scan to perform.
type ScanType string

const (
	ScanTypeFull        ScanType = "full"
	ScanTypeIncremental ScanType = "incremental"
)

// JobStatus represents the status of a scan job.
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusComplete  JobStatus = "complete"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// Stats tracks scan progress statistics.
type Stats struct {
	StartedAt    time.Time
	FilesScanned int
	FilesAdded   int
	FilesUpdated int
	FilesSkipped int
	FilesDeleted int
	Errors       []FileError
}

// FileError records an error encountered while processing a file.
type FileError struct {
	Path    string
	Message string
}

// fileProcessor handles processing individual files during a scan.
// This interface allows mocking for tests without requiring a real database.
type fileProcessor interface {
	ProcessFile(ctx context.Context, folder mediaFolder, path string, info os.FileInfo, scanTime time.Time) (added, updated bool, err error)
}

// dbFileProcessor is the production implementation that uses the database.
type dbFileProcessor struct {
	pool      *pgxpool.Pool
	mediaType MediaTypeDetector
}

func (p *dbFileProcessor) ProcessFile(ctx context.Context, folder mediaFolder, path string, info os.FileInfo, scanTime time.Time) (added, updated bool, err error) {
	err = pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		added, updated, err = p.processFileWithTx(ctx, tx, folder, path, info, scanTime)
		return err
	})
	return added, updated, err
}

// processFileWithTx contains the actual file processing logic within a transaction.
func (p *dbFileProcessor) processFileWithTx(ctx context.Context, tx pgx.Tx, folder mediaFolder, path string, info os.FileInfo, scanTime time.Time) (added, updated bool, err error) {
	relPath, err := filepath.Rel(folder.path, path)
	if err != nil {
		return false, false, fmt.Errorf("failed to get relative path: %w", err)
	}

	// Determine media type
	isDir := info.IsDir()
	mediaType := p.mediaType.Detect(path, info)

	// Skip non-media files (but keep directories for navigation)
	if mediaType == MediaTypeUnknown && !isDir {
		return false, false, nil
	}

	// Get parent path
	parentPath := ""
	if relPath != "." && relPath != "" {
		parentPath = filepath.Dir(path)
		if parentPath == folder.path {
			parentPath = ""
		}
	}

	// Check if file already exists
	var existingID int64
	var existingChangedAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, changed_at FROM media_files WHERE path = $1
	`, path).Scan(&existingID, &existingChangedAt)

	exists := err == nil
	if err != nil && err != pgx.ErrNoRows {
		return false, false, fmt.Errorf("failed to check existing file: %w", err)
	}

	// Check if file has changed since last scan
	fileModTime := info.ModTime()
	if exists && !fileModTime.After(existingChangedAt) && !existingChangedAt.IsZero() {
		// File hasn't changed - just update last_scanned_at
		_, err = tx.Exec(ctx, `
			UPDATE media_files SET last_scanned_at = $2, is_present = true
			WHERE id = $1
		`, existingID, scanTime)
		return false, false, err
	}

	// Extract metadata for media files
	var title, album, artist, albumArtist, genre *string
	var discNumber, trackNumber, year, bitRate, durationSeconds *int
	var isVariableBitRate bool
	var fileSize int64

	fileSize = info.Size()

	if !isDir && mediaType != MediaTypeUnknown {
		metadata := p.mediaType.ExtractMetadata(path, info)
		title = metadata.Title
		album = metadata.Album
		artist = metadata.Artist
		albumArtist = metadata.AlbumArtist
		genre = metadata.Genre
		discNumber = metadata.DiscNumber
		trackNumber = metadata.TrackNumber
		year = metadata.Year
		bitRate = metadata.BitRate
		durationSeconds = metadata.DurationSeconds
		isVariableBitRate = metadata.IsVariableBitRate

		// Use filename as title if not detected
		if title == nil {
			name := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
			title = &name
		}
	}

	// Determine format from extension
	format := strings.TrimPrefix(filepath.Ext(path), ".")
	if format == "" {
		format = "unknown"
	}

	// Find cover art path for directories
	var coverArtPath *string
	if isDir {
		coverArtPath = p.findCoverArt(path)
	}

	// Upsert media file
	if exists {
		// Update existing record
		_, err = tx.Exec(ctx, `
			UPDATE media_files SET
				folder_id = $2,
				media_type = $3,
				format = $4,
				title = $5,
				album = $6,
				artist = $7,
				album_artist = $8,
				disc_number = $9,
				track_number = $10,
				year = $11,
				genre = $12,
				bit_rate = $13,
				is_variable_bit_rate = $14,
				duration_seconds = $15,
				file_size = $16,
				cover_art_path = COALESCE($17, cover_art_path),
				parent_path = $18,
				changed_at = $19,
				last_scanned_at = $20,
				is_present = true
			WHERE id = $1
		`, existingID, folder.id, mediaType, format, title, album, artist, albumArtist,
			discNumber, trackNumber, year, genre, bitRate, isVariableBitRate, durationSeconds,
			fileSize, coverArtPath, parentPath, fileModTime, scanTime)
		return false, true, err
	}

	// Insert new record
	_, err = tx.Exec(ctx, `
		INSERT INTO media_files (
			path, folder_id, media_type, format, title, album, artist, album_artist,
			disc_number, track_number, year, genre, bit_rate, is_variable_bit_rate,
			duration_seconds, file_size, cover_art_path, parent_path,
			created_at, changed_at, last_scanned_at, is_present
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18,
			NOW(), $19, $20, true
		)
	`, path, folder.id, mediaType, format, title, album, artist, albumArtist,
		discNumber, trackNumber, year, genre, bitRate, isVariableBitRate, durationSeconds,
		fileSize, coverArtPath, parentPath, fileModTime, scanTime)

	return true, false, err
}

// findCoverArt looks for cover art files in a directory.
func (p *dbFileProcessor) findCoverArt(dirPath string) *string {
	coverArtNames := []string{
		"cover.jpg", "cover.png", "cover.gif",
		"folder.jpg", "folder.png", "folder.gif",
		"album.jpg", "album.png", "album.gif",
		"front.jpg", "front.png", "front.gif",
		"artwork.jpg", "artwork.png", "artwork.gif",
	}

	for _, name := range coverArtNames {
		coverPath := filepath.Join(dirPath, name)
		if _, err := os.Stat(coverPath); err == nil {
			return &coverPath
		}
	}

	return nil
}

// Scanner handles media library scanning operations.
type Scanner struct {
	pool          *pgxpool.Pool
	cfg           *config.Config
	mediaType     MediaTypeDetector
	fileProcessor fileProcessor
}

// New creates a new Scanner instance.
func New(pool *pgxpool.Pool, cfg *config.Config) *Scanner {
	mediaType := &DefaultMediaTypeDetector{}
	return &Scanner{
		pool:      pool,
		cfg:       cfg,
		mediaType: mediaType,
		fileProcessor: &dbFileProcessor{
			pool:      pool,
			mediaType: mediaType,
		},
	}
}

// FullScan performs a complete scan of all configured media folders.
// This scans all files regardless of modification time.
func (s *Scanner) FullScan(ctx context.Context) (*Stats, error) {
	return s.scan(ctx, ScanTypeFull)
}

// IncrementalScan performs an incremental scan of changed files only.
// Files are scanned if their modification time is after the last scan completion.
func (s *Scanner) IncrementalScan(ctx context.Context) (*Stats, error) {
	return s.scan(ctx, ScanTypeIncremental)
}

// scan performs the actual scanning work.
func (s *Scanner) scan(ctx context.Context, scanType ScanType) (*Stats, error) {
	log.Printf("Starting %s media library scan...", scanType)

	// Get media folders from database
	folders, err := s.getMediaFolders(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get media folders: %w", err)
	}

	if len(folders) == 0 {
		return nil, fmt.Errorf("no media folders configured")
	}

	// Create scan job for tracking
	jobID, err := s.createScanJob(ctx, scanType)
	if err != nil {
		return nil, fmt.Errorf("failed to create scan job: %w", err)
	}

	// Track scan statistics
	stats := &Stats{
		StartedAt: time.Now(),
	}

	// Ensure job is marked complete even on failure
	defer func() {
		if err != nil {
			s.markScanJobFailed(ctx, jobID, err.Error())
		}
	}()

	// Get last scan time for incremental scans
	var lastScanTime time.Time
	if scanType == ScanTypeIncremental {
		lastScanTime = s.getLastScanTime(ctx)
		log.Printf("Incremental scan: looking for files modified after %s", lastScanTime.Format(time.RFC3339))
	}

	// Scan each folder
	for _, folder := range folders {
		log.Printf("Scanning folder: %s (%s)", folder.name, folder.path)

		if err := s.scanFolder(ctx, folder, stats, scanType, lastScanTime); err != nil {
			return nil, fmt.Errorf("failed to scan folder %s: %w", folder.path, err)
		}

		// Update scan job progress periodically
		s.updateScanJobProgress(ctx, jobID, stats)
	}

	// Mark non-present files (files that were deleted from disk)
	log.Println("Marking non-present files...")
	if err := s.markNonPresent(ctx, stats.StartedAt); err != nil {
		return nil, fmt.Errorf("failed to mark non-present files: %w", err)
	}

	// Update genre statistics
	log.Println("Updating genre statistics...")
	if err := s.updateGenreStats(ctx); err != nil {
		log.Printf("Warning: failed to update genre stats: %v", err)
	}

	// Mark scan job complete
	if err := s.markScanJobComplete(ctx, jobID, stats); err != nil {
		return nil, fmt.Errorf("failed to mark scan job complete: %w", err)
	}

	log.Printf("Scan complete! Scanned: %d, Added: %d, Updated: %d, Skipped: %d, Errors: %d",
		stats.FilesScanned, stats.FilesAdded, stats.FilesUpdated, stats.FilesSkipped, len(stats.Errors))

	return stats, nil
}

// mediaFolder represents a media folder entry.
type mediaFolder struct {
	id   int64
	path string
	name string
}

// getMediaFolders retrieves all enabled media folders from the database.
func (s *Scanner) getMediaFolders(ctx context.Context) ([]mediaFolder, error) {
	rows, err := s.pool.Query(ctx, `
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

// getLastScanTime returns the completion time of the last successful scan.
func (s *Scanner) getLastScanTime(ctx context.Context) time.Time {
	var lastScan time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(completed_at), '1970-01-01'::timestamp)
		FROM scan_jobs
		WHERE status = 'complete'
	`).Scan(&lastScan)
	if err != nil {
		return time.Time{}
	}
	return lastScan
}

// createScanJob creates a new scan job entry.
func (s *Scanner) createScanJob(ctx context.Context, scanType ScanType) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO scan_jobs (status, started_at)
		VALUES ('running', NOW())
		RETURNING id
	`).Scan(&id)
	return id, err
}

// updateScanJobProgress updates the scan job with current progress.
func (s *Scanner) updateScanJobProgress(ctx context.Context, jobID int64, stats *Stats) {
	_, err := s.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET files_scanned = $2, files_added = $3, files_updated = $4
		WHERE id = $1
	`, jobID, stats.FilesScanned, stats.FilesAdded, stats.FilesUpdated)
	if err != nil {
		log.Printf("Warning: failed to update scan job progress: %v", err)
	}
}

// markScanJobComplete marks a scan job as complete.
func (s *Scanner) markScanJobComplete(ctx context.Context, jobID int64, stats *Stats) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET status = 'complete', completed_at = NOW(),
		    files_scanned = $2, files_added = $3, files_updated = $4, files_deleted = $5
		WHERE id = $1
	`, jobID, stats.FilesScanned, stats.FilesAdded, stats.FilesUpdated, stats.FilesDeleted)
	return err
}

// markScanJobFailed marks a scan job as failed.
func (s *Scanner) markScanJobFailed(ctx context.Context, jobID int64, errMsg string) {
	_, err := s.pool.Exec(ctx, `
		UPDATE scan_jobs
		SET status = 'failed', completed_at = NOW(), error_message = $2
		WHERE id = $1
	`, jobID, errMsg)
	if err != nil {
		log.Printf("Warning: failed to mark scan job as failed: %v", err)
	}
}

// markNonPresent marks files that weren't scanned in this run as not present.
func (s *Scanner) markNonPresent(ctx context.Context, scanTime time.Time) error {
	// Mark media files as not present
	result, err := s.pool.Exec(ctx, `
		UPDATE media_files
		SET is_present = false
		WHERE last_scanned_at < $1 AND is_present = true
	`, scanTime)
	if err != nil {
		return err
	}

	// Count deleted files (approximation based on rows affected)
	// Note: This is a simplification; a more accurate count would require separate tracking

	// Mark artists as not present if they have no present albums
	_, err = s.pool.Exec(ctx, `
		UPDATE artists
		SET is_present = false
		WHERE name NOT IN (
			SELECT DISTINCT artist FROM albums WHERE is_present = true
		) AND is_present = true
	`)
	if err != nil {
		return err
	}

	// Mark albums as not present if they have no present tracks
	_, err = s.pool.Exec(ctx, `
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

	log.Printf("Marked %d files as not present", result.RowsAffected())
	return nil
}

// updateGenreStats updates genre statistics based on current library state.
func (s *Scanner) updateGenreStats(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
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

// scanFolder scans a single media folder recursively.
func (s *Scanner) scanFolder(ctx context.Context, folder mediaFolder, stats *Stats, scanType ScanType, lastScanTime time.Time) error {
	scanTime := time.Now()

	return filepath.WalkDir(folder.path, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsPermission(walkErr) {
				log.Printf("  Skipping inaccessible: %s", path)
				stats.FilesSkipped++
				return nil
			}
			// Log but don't fail the entire scan for a single file error
			stats.Errors = append(stats.Errors, FileError{
				Path:    path,
				Message: walkErr.Error(),
			})
			log.Printf("  Error accessing %s: %v", path, walkErr)
			return nil
		}

		// Skip hidden files and directories
		if strings.HasPrefix(filepath.Base(path), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		info, err := d.Info()
		if err != nil {
			stats.Errors = append(stats.Errors, FileError{
				Path:    path,
				Message: fmt.Sprintf("failed to get file info: %v", err),
			})
			log.Printf("  Error getting info for %s: %v", path, err)
			return nil
		}

		// For incremental scans, skip files that haven't been modified
		if scanType == ScanTypeIncremental && !info.IsDir() {
			if !info.ModTime().After(lastScanTime) {
				stats.FilesSkipped++
				return nil
			}
		}

		// Process in a transaction for restart-safety
		added, updated, err := s.fileProcessor.ProcessFile(ctx, folder, path, info, scanTime)
		if added {
			stats.FilesAdded++
		}
		if updated {
			stats.FilesUpdated++
		}

		if err != nil {
			stats.Errors = append(stats.Errors, FileError{
				Path:    path,
				Message: err.Error(),
			})
			log.Printf("  Warning: failed to process %s: %v", path, err)
			return nil
		}

		if added || updated {
			stats.FilesScanned++
		}

		if stats.FilesScanned > 0 && stats.FilesScanned%250 == 0 {
			log.Printf("  Scanned %d entries...", stats.FilesScanned)
		}

		return nil
	})
}

// processFile processes a single file or directory and upserts it to the database.
func (s *Scanner) processFile(ctx context.Context, tx pgx.Tx, folder mediaFolder, path string, info os.FileInfo, scanTime time.Time) (added, updated bool, err error) {
	relPath, err := filepath.Rel(folder.path, path)
	if err != nil {
		return false, false, fmt.Errorf("failed to get relative path: %w", err)
	}

	// Determine media type
	isDir := info.IsDir()
	mediaType := s.mediaType.Detect(path, info)

	// Skip non-media files (but keep directories for navigation)
	if mediaType == MediaTypeUnknown && !isDir {
		return false, false, nil
	}

	// Get parent path
	parentPath := ""
	if relPath != "." && relPath != "" {
		parentPath = filepath.Dir(path)
		if parentPath == folder.path {
			parentPath = ""
		}
	}

	// Check if file already exists
	var existingID int64
	var existingChangedAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, changed_at FROM media_files WHERE path = $1
	`, path).Scan(&existingID, &existingChangedAt)

	exists := err == nil
	if err != nil && err != pgx.ErrNoRows {
		return false, false, fmt.Errorf("failed to check existing file: %w", err)
	}

	// Check if file has changed since last scan
	fileModTime := info.ModTime()
	if exists && !fileModTime.After(existingChangedAt) && !existingChangedAt.IsZero() {
		// File hasn't changed - just update last_scanned_at
		_, err = tx.Exec(ctx, `
			UPDATE media_files SET last_scanned_at = $2, is_present = true
			WHERE id = $1
		`, existingID, scanTime)
		return false, false, err
	}

	// Extract metadata for media files
	var title, album, artist, albumArtist, genre *string
	var discNumber, trackNumber, year, bitRate, durationSeconds *int
	var isVariableBitRate bool
	var fileSize int64

	fileSize = info.Size()

	if !isDir && mediaType != MediaTypeUnknown {
		metadata := s.mediaType.ExtractMetadata(path, info)
		title = metadata.Title
		album = metadata.Album
		artist = metadata.Artist
		albumArtist = metadata.AlbumArtist
		genre = metadata.Genre
		discNumber = metadata.DiscNumber
		trackNumber = metadata.TrackNumber
		year = metadata.Year
		bitRate = metadata.BitRate
		durationSeconds = metadata.DurationSeconds
		isVariableBitRate = metadata.IsVariableBitRate

		// Use filename as title if not detected
		if title == nil {
			name := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
			title = &name
		}
	}

	// Determine format from extension
	format := strings.TrimPrefix(filepath.Ext(path), ".")
	if format == "" {
		format = "unknown"
	}

	// Find cover art path for directories
	var coverArtPath *string
	if isDir {
		coverArtPath = s.findCoverArt(path)
	}

	// Upsert media file
	if exists {
		// Update existing record
		_, err = tx.Exec(ctx, `
			UPDATE media_files SET
				folder_id = $2,
				media_type = $3,
				format = $4,
				title = $5,
				album = $6,
				artist = $7,
				album_artist = $8,
				disc_number = $9,
				track_number = $10,
				year = $11,
				genre = $12,
				bit_rate = $13,
				is_variable_bit_rate = $14,
				duration_seconds = $15,
				file_size = $16,
				cover_art_path = COALESCE($17, cover_art_path),
				parent_path = $18,
				changed_at = $19,
				last_scanned_at = $20,
				is_present = true
			WHERE id = $1
		`, existingID, folder.id, mediaType, format, title, album, artist, albumArtist,
			discNumber, trackNumber, year, genre, bitRate, isVariableBitRate, durationSeconds,
			fileSize, coverArtPath, parentPath, fileModTime, scanTime)
		return false, true, err
	}

	// Insert new record
	_, err = tx.Exec(ctx, `
		INSERT INTO media_files (
			path, folder_id, media_type, format, title, album, artist, album_artist,
			disc_number, track_number, year, genre, bit_rate, is_variable_bit_rate,
			duration_seconds, file_size, cover_art_path, parent_path,
			created_at, changed_at, last_scanned_at, is_present
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18,
			NOW(), $19, $20, true
		)
	`, path, folder.id, mediaType, format, title, album, artist, albumArtist,
		discNumber, trackNumber, year, genre, bitRate, isVariableBitRate, durationSeconds,
		fileSize, coverArtPath, parentPath, fileModTime, scanTime)

	return true, false, err
}

// findCoverArt looks for cover art files in a directory.
func (s *Scanner) findCoverArt(dirPath string) *string {
	coverArtNames := []string{
		"cover.jpg", "cover.png", "cover.gif",
		"folder.jpg", "folder.png", "folder.gif",
		"album.jpg", "album.png", "album.gif",
		"front.jpg", "front.png", "front.gif",
		"artwork.jpg", "artwork.png", "artwork.gif",
	}

	for _, name := range coverArtNames {
		coverPath := filepath.Join(dirPath, name)
		if _, err := os.Stat(coverPath); err == nil {
			return &coverPath
		}
	}

	return nil
}
