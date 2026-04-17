package importer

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
)

// scanner handles recursive scanning of a media folder.
type scanner struct {
	pool      *pgxpool.Pool
	folder    mediaFolder
	scanTime  time.Time
	mediaType mediaTypeDetector
}

// newScanner creates a new scanner for the given folder.
func newScanner(pool *pgxpool.Pool, folder mediaFolder) *scanner {
	return &scanner{
		pool:      pool,
		folder:    folder,
		scanTime:  time.Now(),
		mediaType: &defaultMediaTypeDetector{AudiobookClassifier: newAudiobookFolderClassifier(nil)},
	}
}

// scanCallback is called for each file/directory encountered during scanning.
type scanCallback func(ctx context.Context, tx pgx.Tx, path string, info os.FileInfo) error

// scan recursively scans the folder and calls the callback for each entry.
func (s *scanner) scan(ctx context.Context, callback scanCallback) error {
	return filepath.WalkDir(s.folder.path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsPermission(err) {
				log.Printf("  Skipping inaccessible: %s", path)
				return nil
			}
			return err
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
			return err
		}

		// Process in a transaction for restart-safety
		return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			return callback(ctx, tx, path, info)
		})
	})
}

// processFile processes a single file or directory and upserts it to the database.
// Returns (added, updated, error) indicating whether the file was newly added or updated.
func (s *scanner) processFile(ctx context.Context, tx pgx.Tx, path string, info os.FileInfo) (added, updated bool, err error) {
	relPath, err := filepath.Rel(s.folder.path, path)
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
		if parentPath == s.folder.path {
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
		`, existingID, s.scanTime)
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
		`, existingID, s.folder.id, mediaType, format, title, album, artist, albumArtist,
			discNumber, trackNumber, year, genre, bitRate, isVariableBitRate, durationSeconds,
			fileSize, coverArtPath, parentPath, fileModTime, s.scanTime)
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
	`, path, s.folder.id, mediaType, format, title, album, artist, albumArtist,
		discNumber, trackNumber, year, genre, bitRate, isVariableBitRate, durationSeconds,
		fileSize, coverArtPath, parentPath, fileModTime, s.scanTime)

	return true, false, err
}

// findCoverArt looks for cover art files in a directory.
func (s *scanner) findCoverArt(dirPath string) *string {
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

// MediaType represents the type of media file.
type MediaType string

const (
	MediaTypeMusic     MediaType = "music"
	MediaTypeVideo     MediaType = "video"
	MediaTypeAudio     MediaType = "audio"
	MediaTypeAudiobook MediaType = "audiobook"
	MediaTypeUnknown   MediaType = "unknown"
)

// mediaTypeDetector determines the media type of a file.
type mediaTypeDetector interface {
	Detect(path string, info os.FileInfo) MediaType
	ExtractMetadata(path string, info os.FileInfo) *FileMetadata
}

// FileMetadata holds extracted metadata from a media file.
type FileMetadata struct {
	Title             *string
	Album             *string
	Artist            *string
	AlbumArtist       *string
	Genre             *string
	DiscNumber        *int
	TrackNumber       *int
	Year              *int
	BitRate           *int
	DurationSeconds   *int
	IsVariableBitRate bool
	// Audiobook-specific fields
	Narrator       *string
	Author         *string
	SeriesName     *string
	SeriesPosition *string
	Chapters       []ChapterEntry
}

// ChapterEntry represents a single chapter within an audiobook file.
type ChapterEntry struct {
	Title          string
	StartMillis    int64
	DurationMillis int64
}

// defaultMediaTypeDetector implements media type detection.
type defaultMediaTypeDetector struct {
	AudiobookClassifier audiobookFolderClassifier
}

type audiobookFolderClassifier interface {
	IsAudiobookFolder(dirPath string) bool
}

type fileExistsFunc func(path string) bool

type defaultAudiobookFolderClassifier struct {
	cache      map[string]bool
	fileExists fileExistsFunc
}

var audiobookMarkerFiles = []string{
	"audiobook.json",
	"metadata.opf",
	"book.nfo",
	"audiobook.nfo",
}

func newAudiobookFolderClassifier(fe fileExistsFunc) *defaultAudiobookFolderClassifier {
	if fe == nil {
		fe = func(path string) bool {
			_, err := os.Stat(path)
			return err == nil
		}
	}
	return &defaultAudiobookFolderClassifier{
		cache:      make(map[string]bool),
		fileExists: fe,
	}
}

func (c *defaultAudiobookFolderClassifier) IsAudiobookFolder(dirPath string) bool {
	if result, ok := c.cache[dirPath]; ok {
		return result
	}
	result := false
	for _, marker := range audiobookMarkerFiles {
		if c.fileExists(filepath.Join(dirPath, marker)) {
			result = true
			break
		}
	}
	c.cache[dirPath] = result
	return result
}

var multiFileAudiobookExts = map[string]bool{
	".mp3":  true,
	".flac": true,
}

// Detect determines the media type based on file extension.
func (d *defaultMediaTypeDetector) Detect(path string, info os.FileInfo) MediaType {
	if info.IsDir() {
		return MediaTypeUnknown
	}

	ext := strings.ToLower(filepath.Ext(path))

	if ext == ".m4b" {
		return MediaTypeAudiobook
	}

	musicExts := map[string]bool{
		".mp3": true, ".flac": true, ".ogg": true, ".m4a": true,
		".aac": true, ".wma": true, ".ape": true, ".wav": true,
		".alac": true, ".opus": true, ".aiff": true,
	}
	if musicExts[ext] {
		if multiFileAudiobookExts[ext] && d.AudiobookClassifier != nil {
			dir := filepath.Dir(path)
			if dir != "." && d.AudiobookClassifier.IsAudiobookFolder(dir) {
				return MediaTypeAudiobook
			}
		}
		return MediaTypeMusic
	}

	videoExts := map[string]bool{
		".mp4": true, ".mkv": true, ".avi": true, ".mov": true,
		".wmv": true, ".flv": true, ".webm": true, ".m4v": true,
		".mpeg": true, ".mpg": true, ".3gp": true,
	}
	if videoExts[ext] {
		return MediaTypeVideo
	}

	audioExts := map[string]bool{
		".aax": true,
	}
	if audioExts[ext] {
		return MediaTypeAudio
	}

	return MediaTypeUnknown
}

// ExtractMetadata extracts metadata from a media file.
// This is a placeholder - in production, this would use a library like
// taglib or ffmpeg to extract actual metadata.
func (d *defaultMediaTypeDetector) ExtractMetadata(path string, info os.FileInfo) *FileMetadata {
	// Placeholder implementation - returns empty metadata
	// Real implementation would use audio/video metadata extraction library
	return &FileMetadata{}
}
