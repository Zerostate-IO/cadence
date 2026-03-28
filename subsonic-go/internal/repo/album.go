package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Album represents an album entity from the database.
type Album struct {
	ID            int64
	Path          string
	Name          string
	Artist        string
	SongCount     int
	Duration      int // seconds
	CoverArtPath  string
	Year          int
	Genre         string
	PlayCount     int
	FolderID      *int64
	LastScannedAt *int64 // epoch millis
}

// AlbumRepository provides access to album data.
type AlbumRepository struct {
	db *pgxpool.Pool
}

// NewAlbumRepository creates a new album repository.
func NewAlbumRepository(db *pgxpool.Pool) *AlbumRepository {
	return &AlbumRepository{db: db}
}

// GetByArtistID returns all albums for a specific artist.
func (r *AlbumRepository) GetByArtistID(ctx context.Context, artistID int64) ([]Album, error) {
	query := `
		SELECT a.id, a.path, a.name, a.artist, a.song_count, a.duration_seconds,
		       a.cover_art_path, a.year, a.genre, a.play_count, a.folder_id,
		       EXTRACT(EPOCH FROM a.last_scanned_at) * 1000
		FROM albums a
		JOIN artists ar ON a.artist = ar.name
		WHERE ar.id = $1 AND a.is_present = true
		ORDER BY a.year, a.name
	`
	rows, err := r.db.Query(ctx, query, artistID)
	if err != nil {
		return nil, fmt.Errorf("query albums by artist: %w", err)
	}
	defer rows.Close()

	var albums []Album
	for rows.Next() {
		var a Album
		var lastScanned *float64
		if err := rows.Scan(&a.ID, &a.Path, &a.Name, &a.Artist, &a.SongCount, &a.Duration,
			&a.CoverArtPath, &a.Year, &a.Genre, &a.PlayCount, &a.FolderID, &lastScanned); err != nil {
			return nil, fmt.Errorf("scan album: %w", err)
		}
		if lastScanned != nil {
			ms := int64(*lastScanned)
			a.LastScannedAt = &ms
		}
		albums = append(albums, a)
	}
	return albums, rows.Err()
}

// GetByID returns an album by ID.
func (r *AlbumRepository) GetByID(ctx context.Context, id int64) (*Album, error) {
	query := `
		SELECT id, path, name, artist, song_count, duration_seconds,
		       cover_art_path, year, genre, play_count, folder_id,
		       EXTRACT(EPOCH FROM last_scanned_at) * 1000
		FROM albums
		WHERE id = $1 AND is_present = true
	`
	var a Album
	var lastScanned *float64
	err := r.db.QueryRow(ctx, query, id).Scan(
		&a.ID, &a.Path, &a.Name, &a.Artist, &a.SongCount, &a.Duration,
		&a.CoverArtPath, &a.Year, &a.Genre, &a.PlayCount, &a.FolderID, &lastScanned,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get album by id: %w", err)
	}
	if lastScanned != nil {
		ms := int64(*lastScanned)
		a.LastScannedAt = &ms
	}
	return &a, nil
}

// GetAll returns all albums that are present.
func (r *AlbumRepository) GetAll(ctx context.Context) ([]Album, error) {
	query := `
		SELECT id, path, name, artist, song_count, duration_seconds,
		       cover_art_path, year, genre, play_count, folder_id,
		       EXTRACT(EPOCH FROM last_scanned_at) * 1000
		FROM albums
		WHERE is_present = true
		ORDER BY artist, name
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query albums: %w", err)
	}
	defer rows.Close()

	var albums []Album
	for rows.Next() {
		var a Album
		var lastScanned *float64
		if err := rows.Scan(
			&a.ID, &a.Path, &a.Name, &a.Artist, &a.SongCount, &a.Duration,
			&a.CoverArtPath, &a.Year, &a.Genre, &a.PlayCount, &a.FolderID, &lastScanned,
		); err != nil {
			return nil, fmt.Errorf("scan album: %w", err)
		}
		if lastScanned != nil {
			ms := int64(*lastScanned)
			a.LastScannedAt = &ms
		}
		albums = append(albums, a)
	}
	return albums, rows.Err()
}

// Search performs a search for albums matching the query.
func (r *AlbumRepository) Search(ctx context.Context, query string, limit int) ([]Album, error) {
	sql := `
		SELECT id, path, name, artist, song_count, duration_seconds,
		       cover_art_path, year, genre, play_count, folder_id,
		       EXTRACT(EPOCH FROM last_scanned_at) * 1000
		FROM albums
		WHERE is_present = true
		  AND (name ILIKE '%' || $1 || '%' OR name % $1)
		ORDER BY similarity(name, $1) DESC
		LIMIT $2
	`
	rows, err := r.db.Query(ctx, sql, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search albums: %w", err)
	}
	defer rows.Close()

	var albums []Album
	for rows.Next() {
		var a Album
		var lastScanned *float64
		if err := rows.Scan(
			&a.ID, &a.Path, &a.Name, &a.Artist, &a.SongCount, &a.Duration,
			&a.CoverArtPath, &a.Year, &a.Genre, &a.PlayCount, &a.FolderID, &lastScanned,
		); err != nil {
			return nil, fmt.Errorf("scan album: %w", err)
		}
		if lastScanned != nil {
			ms := int64(*lastScanned)
			a.LastScannedAt = &ms
		}
		albums = append(albums, a)
	}
	return albums, rows.Err()
}

// GetByFolderID returns all albums in a specific folder.
func (r *AlbumRepository) GetByFolderID(ctx context.Context, folderID int64) ([]Album, error) {
	query := `
		SELECT id, path, name, artist, song_count, duration_seconds,
		       cover_art_path, year, genre, play_count, folder_id,
		       EXTRACT(EPOCH FROM last_scanned_at) * 1000
		FROM albums
		WHERE is_present = true AND folder_id = $1
		ORDER BY artist, name
	`
	rows, err := r.db.Query(ctx, query, folderID)
	if err != nil {
		return nil, fmt.Errorf("query albums by folder: %w", err)
	}
	defer rows.Close()

	var albums []Album
	for rows.Next() {
		var a Album
		var lastScanned *float64
		if err := rows.Scan(
			&a.ID, &a.Path, &a.Name, &a.Artist, &a.SongCount, &a.Duration,
			&a.CoverArtPath, &a.Year, &a.Genre, &a.PlayCount, &a.FolderID, &lastScanned,
		); err != nil {
			return nil, fmt.Errorf("scan album: %w", err)
		}
		if lastScanned != nil {
			ms := int64(*lastScanned)
			a.LastScannedAt = &ms
		}
		albums = append(albums, a)
	}
	return albums, rows.Err()
}
