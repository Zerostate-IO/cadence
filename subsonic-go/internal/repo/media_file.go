package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MediaType represents the type of media file.
type MediaType string

const (
	MediaTypeMusic     MediaType = "music"
	MediaTypePodcast   MediaType = "podcast"
	MediaTypeAudiobook MediaType = "audiobook"
	MediaTypeVideo     MediaType = "video"
)

// MediaFile represents a media file entity from the database.
type MediaFile struct {
	ID                int64
	Path              string
	FolderID          int64
	MediaType         MediaType
	Format            string
	Title             string
	Album             string
	Artist            string
	AlbumArtist       string
	DiscNumber        int
	TrackNumber       int
	Year              int
	Genre             string
	BitRate           int
	IsVariableBitRate bool
	Duration          int
	FileSize          int64
	Width             int
	Height            int
	CoverArtPath      string
	ParentPath        string
	PlayCount         int
	Comment           string
	IsPresent         bool
	IsDirectory       bool
	CreatedAt         time.Time
	ChangedAt         *time.Time
	LastScannedAt     *time.Time
}

// MediaFileRepository provides access to media file data.
type MediaFileRepository struct {
	db *pgxpool.Pool
}

// NewMediaFileRepository creates a new media file repository.
func NewMediaFileRepository(db *pgxpool.Pool) *MediaFileRepository {
	return &MediaFileRepository{db: db}
}

// GetByID returns a media file by ID.
func (r *MediaFileRepository) GetByID(ctx context.Context, id int64) (*MediaFile, error) {
	query := `
		SELECT id, path, folder_id, media_type,
		       COALESCE(format, ''), COALESCE(title, ''), COALESCE(album, ''), COALESCE(artist, ''),
		       COALESCE(album_artist, ''), COALESCE(disc_number, 0), COALESCE(track_number, 0), COALESCE(year, 0),
		       COALESCE(genre, ''), COALESCE(bit_rate, 0),
		       is_variable_bit_rate, COALESCE(duration_seconds, 0), COALESCE(file_size, 0),
		       COALESCE(width, 0), COALESCE(height, 0),
		       COALESCE(cover_art_path, ''), COALESCE(parent_path, ''),
		       COALESCE(play_count, 0), COALESCE(comment, ''), is_present,
		       created_at, changed_at, last_scanned_at
		FROM media_files
		WHERE id = $1 AND is_present = true
	`
	var mf MediaFile
	var changedAt, lastScannedAt *time.Time
	err := r.db.QueryRow(ctx, query, id).Scan(
		&mf.ID, &mf.Path, &mf.FolderID, &mf.MediaType, &mf.Format, &mf.Title, &mf.Album, &mf.Artist,
		&mf.AlbumArtist, &mf.DiscNumber, &mf.TrackNumber, &mf.Year, &mf.Genre, &mf.BitRate,
		&mf.IsVariableBitRate, &mf.Duration, &mf.FileSize, &mf.Width, &mf.Height,
		&mf.CoverArtPath, &mf.ParentPath, &mf.PlayCount, &mf.Comment, &mf.IsPresent,
		&mf.CreatedAt, &changedAt, &lastScannedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get media file by id: %w", err)
	}
	mf.ChangedAt = changedAt
	mf.LastScannedAt = lastScannedAt
	return &mf, nil
}

// GetByPath returns a media file by path.
func (r *MediaFileRepository) GetByPath(ctx context.Context, path string) (*MediaFile, error) {
	query := `
		SELECT id, path, folder_id, media_type, format, title, album, artist,
		       album_artist, disc_number, track_number, year, genre, bit_rate,
		       is_variable_bit_rate, duration_seconds, file_size, width, height,
		       cover_art_path, parent_path, play_count, comment, is_present,
		       created_at, changed_at, last_scanned_at
		FROM media_files
		WHERE path = $1 AND is_present = true
	`
	var mf MediaFile
	var changedAt, lastScannedAt *time.Time
	err := r.db.QueryRow(ctx, query, path).Scan(
		&mf.ID, &mf.Path, &mf.FolderID, &mf.MediaType, &mf.Format, &mf.Title, &mf.Album, &mf.Artist,
		&mf.AlbumArtist, &mf.DiscNumber, &mf.TrackNumber, &mf.Year, &mf.Genre, &mf.BitRate,
		&mf.IsVariableBitRate, &mf.Duration, &mf.FileSize, &mf.Width, &mf.Height,
		&mf.CoverArtPath, &mf.ParentPath, &mf.PlayCount, &mf.Comment, &mf.IsPresent,
		&mf.CreatedAt, &changedAt, &lastScannedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get media file by path: %w", err)
	}
	mf.ChangedAt = changedAt
	mf.LastScannedAt = lastScannedAt
	return &mf, nil
}

// GetChildren returns all children of a directory.
func (r *MediaFileRepository) GetChildren(ctx context.Context, parentPath string) ([]MediaFile, error) {
	query := `
		SELECT id, path, folder_id, media_type, format, title, album, artist,
		       album_artist, disc_number, track_number, year, genre, bit_rate,
		       is_variable_bit_rate, duration_seconds, file_size, width, height,
		       cover_art_path, parent_path, play_count, comment, is_present,
		       created_at, changed_at, last_scanned_at
		FROM media_files
		WHERE parent_path = $1 AND is_present = true
		ORDER BY 
		  CASE WHEN media_type = 'directory' THEN 0 ELSE 1 END,
		  disc_number, track_number, title
	`
	rows, err := r.db.Query(ctx, query, parentPath)
	if err != nil {
		return nil, fmt.Errorf("query children: %w", err)
	}
	defer rows.Close()

	var files []MediaFile
	for rows.Next() {
		var mf MediaFile
		var changedAt, lastScannedAt *time.Time
		if err := rows.Scan(
			&mf.ID, &mf.Path, &mf.FolderID, &mf.MediaType, &mf.Format, &mf.Title, &mf.Album, &mf.Artist,
			&mf.AlbumArtist, &mf.DiscNumber, &mf.TrackNumber, &mf.Year, &mf.Genre, &mf.BitRate,
			&mf.IsVariableBitRate, &mf.Duration, &mf.FileSize, &mf.Width, &mf.Height,
			&mf.CoverArtPath, &mf.ParentPath, &mf.PlayCount, &mf.Comment, &mf.IsPresent,
			&mf.CreatedAt, &changedAt, &lastScannedAt,
		); err != nil {
			return nil, fmt.Errorf("scan media file: %w", err)
		}
		mf.ChangedAt = changedAt
		mf.LastScannedAt = lastScannedAt
		files = append(files, mf)
	}
	return files, rows.Err()
}

// GetByAlbumID returns all songs in an album.
func (r *MediaFileRepository) GetByAlbumID(ctx context.Context, albumID int64) ([]MediaFile, error) {
	query := `
		SELECT mf.id, mf.path, mf.folder_id, mf.media_type, mf.format, mf.title, mf.album, mf.artist,
		       mf.album_artist, mf.disc_number, mf.track_number, mf.year, mf.genre, mf.bit_rate,
		       mf.is_variable_bit_rate, mf.duration_seconds, mf.file_size, mf.width, mf.height,
		       mf.cover_art_path, mf.parent_path, mf.play_count, mf.comment, mf.is_present,
		       mf.created_at, mf.changed_at, mf.last_scanned_at
		FROM media_files mf
		JOIN albums a ON mf.album = a.name AND mf.artist = a.artist
		WHERE a.id = $1 AND mf.is_present = true AND mf.media_type != 'directory'
		ORDER BY mf.disc_number, mf.track_number, mf.title
	`
	rows, err := r.db.Query(ctx, query, albumID)
	if err != nil {
		return nil, fmt.Errorf("query album songs: %w", err)
	}
	defer rows.Close()

	var files []MediaFile
	for rows.Next() {
		var mf MediaFile
		var changedAt, lastScannedAt *time.Time
		if err := rows.Scan(
			&mf.ID, &mf.Path, &mf.FolderID, &mf.MediaType, &mf.Format, &mf.Title, &mf.Album, &mf.Artist,
			&mf.AlbumArtist, &mf.DiscNumber, &mf.TrackNumber, &mf.Year, &mf.Genre, &mf.BitRate,
			&mf.IsVariableBitRate, &mf.Duration, &mf.FileSize, &mf.Width, &mf.Height,
			&mf.CoverArtPath, &mf.ParentPath, &mf.PlayCount, &mf.Comment, &mf.IsPresent,
			&mf.CreatedAt, &changedAt, &lastScannedAt,
		); err != nil {
			return nil, fmt.Errorf("scan media file: %w", err)
		}
		mf.ChangedAt = changedAt
		mf.LastScannedAt = lastScannedAt
		files = append(files, mf)
	}
	return files, rows.Err()
}

// GetByGenre returns all songs in a specific genre.
func (r *MediaFileRepository) GetByGenre(ctx context.Context, genre string, offset, count int) ([]MediaFile, error) {
	query := `
		SELECT id, path, folder_id, media_type, format, title, album, artist,
		       album_artist, disc_number, track_number, year, genre, bit_rate,
		       is_variable_bit_rate, duration_seconds, file_size, width, height,
		       cover_art_path, parent_path, play_count, comment, is_present,
		       created_at, changed_at, last_scanned_at
		FROM media_files
		WHERE genre = $1 AND is_present = true AND media_type != 'directory'
		ORDER BY album, disc_number, track_number, title
		OFFSET $2 LIMIT $3
	`
	rows, err := r.db.Query(ctx, query, genre, offset, count)
	if err != nil {
		return nil, fmt.Errorf("query songs by genre: %w", err)
	}
	defer rows.Close()

	var files []MediaFile
	for rows.Next() {
		var mf MediaFile
		var changedAt, lastScannedAt *time.Time
		if err := rows.Scan(
			&mf.ID, &mf.Path, &mf.FolderID, &mf.MediaType, &mf.Format, &mf.Title, &mf.Album, &mf.Artist,
			&mf.AlbumArtist, &mf.DiscNumber, &mf.TrackNumber, &mf.Year, &mf.Genre, &mf.BitRate,
			&mf.IsVariableBitRate, &mf.Duration, &mf.FileSize, &mf.Width, &mf.Height,
			&mf.CoverArtPath, &mf.ParentPath, &mf.PlayCount, &mf.Comment, &mf.IsPresent,
			&mf.CreatedAt, &changedAt, &lastScannedAt,
		); err != nil {
			return nil, fmt.Errorf("scan media file: %w", err)
		}
		mf.ChangedAt = changedAt
		mf.LastScannedAt = lastScannedAt
		files = append(files, mf)
	}
	return files, rows.Err()
}

// Search performs a search for media files matching the query.
func (r *MediaFileRepository) Search(ctx context.Context, query string, offset, count int) ([]MediaFile, int, error) {
	// Full-text search using tsvector
	sql := `
		SELECT id, path, folder_id, media_type, format, title, album, artist,
		       album_artist, disc_number, track_number, year, genre, bit_rate,
		       is_variable_bit_rate, duration_seconds, file_size, width, height,
		       cover_art_path, parent_path, play_count, comment, is_present,
		       created_at, changed_at, last_scanned_at
		FROM media_files
		WHERE is_present = true AND media_type != 'directory'
		  AND search_vector @@ plainto_tsquery('english', $1)
		ORDER BY ts_rank(search_vector, plainto_tsquery('english', $1)) DESC
		OFFSET $2 LIMIT $3
	`
	rows, err := r.db.Query(ctx, sql, query, offset, count)
	if err != nil {
		return nil, 0, fmt.Errorf("search media files: %w", err)
	}
	defer rows.Close()

	var files []MediaFile
	for rows.Next() {
		var mf MediaFile
		var changedAt, lastScannedAt *time.Time
		if err := rows.Scan(
			&mf.ID, &mf.Path, &mf.FolderID, &mf.MediaType, &mf.Format, &mf.Title, &mf.Album, &mf.Artist,
			&mf.AlbumArtist, &mf.DiscNumber, &mf.TrackNumber, &mf.Year, &mf.Genre, &mf.BitRate,
			&mf.IsVariableBitRate, &mf.Duration, &mf.FileSize, &mf.Width, &mf.Height,
			&mf.CoverArtPath, &mf.ParentPath, &mf.PlayCount, &mf.Comment, &mf.IsPresent,
			&mf.CreatedAt, &changedAt, &lastScannedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan media file: %w", err)
		}
		mf.ChangedAt = changedAt
		mf.LastScannedAt = lastScannedAt
		files = append(files, mf)
	}

	// Get total count
	var total int
	countQuery := `
		SELECT COUNT(*)
		FROM media_files
		WHERE is_present = true AND media_type != 'directory'
		  AND search_vector @@ plainto_tsquery('english', $1)
	`
	if err := r.db.QueryRow(ctx, countQuery, query).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count search results: %w", err)
	}

	return files, total, rows.Err()
}

// GetRandom returns random songs.
func (r *MediaFileRepository) GetRandom(ctx context.Context, count int, folderID *int64, genre *string, fromYear, toYear *int) ([]MediaFile, error) {
	sql := `
		SELECT id, path, folder_id, media_type, format, title, album, artist,
		       album_artist, disc_number, track_number, year, genre, bit_rate,
		       is_variable_bit_rate, duration_seconds, file_size, width, height,
		       cover_art_path, parent_path, play_count, comment, is_present,
		       created_at, changed_at, last_scanned_at
		FROM media_files
		WHERE is_present = true AND media_type = 'music'
	`
	args := []interface{}{}
	argIdx := 1

	if folderID != nil {
		sql += fmt.Sprintf(" AND folder_id = $%d", argIdx)
		args = append(args, *folderID)
		argIdx++
	}
	if genre != nil {
		sql += fmt.Sprintf(" AND genre = $%d", argIdx)
		args = append(args, *genre)
		argIdx++
	}
	if fromYear != nil {
		sql += fmt.Sprintf(" AND year >= $%d", argIdx)
		args = append(args, *fromYear)
		argIdx++
	}
	if toYear != nil {
		sql += fmt.Sprintf(" AND year <= $%d", argIdx)
		args = append(args, *toYear)
		argIdx++
	}

	sql += fmt.Sprintf(" ORDER BY RANDOM() LIMIT $%d", argIdx)
	args = append(args, count)

	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query random songs: %w", err)
	}
	defer rows.Close()

	var files []MediaFile
	for rows.Next() {
		var mf MediaFile
		var changedAt, lastScannedAt *time.Time
		if err := rows.Scan(
			&mf.ID, &mf.Path, &mf.FolderID, &mf.MediaType, &mf.Format, &mf.Title, &mf.Album, &mf.Artist,
			&mf.AlbumArtist, &mf.DiscNumber, &mf.TrackNumber, &mf.Year, &mf.Genre, &mf.BitRate,
			&mf.IsVariableBitRate, &mf.Duration, &mf.FileSize, &mf.Width, &mf.Height,
			&mf.CoverArtPath, &mf.ParentPath, &mf.PlayCount, &mf.Comment, &mf.IsPresent,
			&mf.CreatedAt, &changedAt, &lastScannedAt,
		); err != nil {
			return nil, fmt.Errorf("scan media file: %w", err)
		}
		mf.ChangedAt = changedAt
		mf.LastScannedAt = lastScannedAt
		files = append(files, mf)
	}
	return files, rows.Err()
}
