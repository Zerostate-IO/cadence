package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StarredMediaFile struct {
	ID          int64
	MediaFileID int64
	Username    string
	CreatedAt   time.Time
}

type StarredArtist struct {
	ID        int64
	ArtistID  int64
	Username  string
	CreatedAt time.Time
}

type StarredAlbum struct {
	ID        int64
	AlbumID   int64
	Username  string
	CreatedAt time.Time
}

type RatingRepository struct {
	db *pgxpool.Pool
}

func NewRatingRepository(db *pgxpool.Pool) *RatingRepository {
	return &RatingRepository{db: db}
}

func (r *RatingRepository) StarMediaFile(ctx context.Context, username string, mediaFileID int64) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO starred_media_files (media_file_id, username) VALUES ($1, $2)
		ON CONFLICT (media_file_id, username) DO NOTHING
	`, mediaFileID, username)
	if err != nil {
		return fmt.Errorf("star media file: %w", err)
	}
	return nil
}

func (r *RatingRepository) UnstarMediaFile(ctx context.Context, username string, mediaFileID int64) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM starred_media_files WHERE media_file_id = $1 AND username = $2
	`, mediaFileID, username)
	if err != nil {
		return fmt.Errorf("unstar media file: %w", err)
	}
	return nil
}

func (r *RatingRepository) StarArtist(ctx context.Context, username string, artistID int64) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO starred_artists (artist_id, username) VALUES ($1, $2)
		ON CONFLICT (artist_id, username) DO NOTHING
	`, artistID, username)
	if err != nil {
		return fmt.Errorf("star artist: %w", err)
	}
	return nil
}

func (r *RatingRepository) UnstarArtist(ctx context.Context, username string, artistID int64) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM starred_artists WHERE artist_id = $1 AND username = $2
	`, artistID, username)
	if err != nil {
		return fmt.Errorf("unstar artist: %w", err)
	}
	return nil
}

func (r *RatingRepository) StarAlbum(ctx context.Context, username string, albumID int64) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO starred_albums (album_id, username) VALUES ($1, $2)
		ON CONFLICT (album_id, username) DO NOTHING
	`, albumID, username)
	if err != nil {
		return fmt.Errorf("star album: %w", err)
	}
	return nil
}

func (r *RatingRepository) UnstarAlbum(ctx context.Context, username string, albumID int64) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM starred_albums WHERE album_id = $1 AND username = $2
	`, albumID, username)
	if err != nil {
		return fmt.Errorf("unstar album: %w", err)
	}
	return nil
}

func (r *RatingRepository) GetStarredMediaFiles(ctx context.Context, username string) ([]int64, error) {
	rows, err := r.db.Query(ctx, `
		SELECT media_file_id FROM starred_media_files WHERE username = $1
	`, username)
	if err != nil {
		return nil, fmt.Errorf("get starred media files: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan starred media file: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *RatingRepository) GetStarredArtists(ctx context.Context, username string) ([]int64, error) {
	rows, err := r.db.Query(ctx, `
		SELECT artist_id FROM starred_artists WHERE username = $1
	`, username)
	if err != nil {
		return nil, fmt.Errorf("get starred artists: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan starred artist: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *RatingRepository) GetStarredAlbums(ctx context.Context, username string) ([]int64, error) {
	rows, err := r.db.Query(ctx, `
		SELECT album_id FROM starred_albums WHERE username = $1
	`, username)
	if err != nil {
		return nil, fmt.Errorf("get starred albums: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan starred album: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *RatingRepository) IsMediaFileStarred(ctx context.Context, username string, mediaFileID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM starred_media_files WHERE media_file_id = $1 AND username = $2
	`, mediaFileID, username).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check media file starred: %w", err)
	}
	return count > 0, nil
}

func (r *RatingRepository) IsArtistStarred(ctx context.Context, username string, artistID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM starred_artists WHERE artist_id = $1 AND username = $2
	`, artistID, username).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check artist starred: %w", err)
	}
	return count > 0, nil
}

func (r *RatingRepository) IsAlbumStarred(ctx context.Context, username string, albumID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM starred_albums WHERE album_id = $1 AND username = $2
	`, albumID, username).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check album starred: %w", err)
	}
	return count > 0, nil
}
