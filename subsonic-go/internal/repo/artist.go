package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Artist represents an artist entity from the database.
type Artist struct {
	ID           int64
	Name         string
	CoverArtPath string
	AlbumCount   int
	FolderID     *int64
}

// ArtistRepository provides access to artist data.
type ArtistRepository struct {
	db *pgxpool.Pool
}

// NewArtistRepository creates a new artist repository.
func NewArtistRepository(db *pgxpool.Pool) *ArtistRepository {
	return &ArtistRepository{db: db}
}

// GetAll returns all artists that are present.
func (r *ArtistRepository) GetAll(ctx context.Context) ([]Artist, error) {
	query := `
		SELECT id, name, cover_art_path, album_count, folder_id
		FROM artists
		WHERE is_present = true
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query artists: %w", err)
	}
	defer rows.Close()

	var artists []Artist
	for rows.Next() {
		var a Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.CoverArtPath, &a.AlbumCount, &a.FolderID); err != nil {
			return nil, fmt.Errorf("scan artist: %w", err)
		}
		artists = append(artists, a)
	}
	return artists, rows.Err()
}

// GetByFolderID returns all artists in a specific folder.
func (r *ArtistRepository) GetByFolderID(ctx context.Context, folderID int64) ([]Artist, error) {
	query := `
		SELECT id, name, cover_art_path, album_count, folder_id
		FROM artists
		WHERE is_present = true AND folder_id = $1
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query, folderID)
	if err != nil {
		return nil, fmt.Errorf("query artists by folder: %w", err)
	}
	defer rows.Close()

	var artists []Artist
	for rows.Next() {
		var a Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.CoverArtPath, &a.AlbumCount, &a.FolderID); err != nil {
			return nil, fmt.Errorf("scan artist: %w", err)
		}
		artists = append(artists, a)
	}
	return artists, rows.Err()
}

// GetByID returns an artist by ID.
func (r *ArtistRepository) GetByID(ctx context.Context, id int64) (*Artist, error) {
	query := `
		SELECT id, name, cover_art_path, album_count, folder_id
		FROM artists
		WHERE id = $1 AND is_present = true
	`
	var a Artist
	err := r.db.QueryRow(ctx, query, id).Scan(&a.ID, &a.Name, &a.CoverArtPath, &a.AlbumCount, &a.FolderID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get artist by id: %w", err)
	}
	return &a, nil
}

// Search performs a search for artists matching the query.
func (r *ArtistRepository) Search(ctx context.Context, query string, limit int) ([]Artist, error) {
	sql := `
		SELECT id, name, cover_art_path, album_count, folder_id
		FROM artists
		WHERE is_present = true
		  AND (name ILIKE '%' || $1 || '%' OR name % $1)
		ORDER BY similarity(name, $1) DESC
		LIMIT $2
	`
	rows, err := r.db.Query(ctx, sql, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search artists: %w", err)
	}
	defer rows.Close()

	var artists []Artist
	for rows.Next() {
		var a Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.CoverArtPath, &a.AlbumCount, &a.FolderID); err != nil {
			return nil, fmt.Errorf("scan artist: %w", err)
		}
		artists = append(artists, a)
	}
	return artists, rows.Err()
}

// GetLastModified returns the most recent last_scanned_at timestamp for artists.
func (r *ArtistRepository) GetLastModified(ctx context.Context) (int64, error) {
	query := `
		SELECT COALESCE(EXTRACT(EPOCH FROM MAX(last_scanned_at)) * 1000, 0)::bigint
		FROM artists
		WHERE is_present = true
	`
	var lastModified int64
	err := r.db.QueryRow(ctx, query).Scan(&lastModified)
	if err != nil {
		return 0, fmt.Errorf("get artist last modified: %w", err)
	}
	return lastModified, nil
}
