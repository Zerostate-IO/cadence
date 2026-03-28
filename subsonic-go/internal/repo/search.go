package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SearchResult holds search results for artists, albums, and songs.
type SearchResult struct {
	Artists []Artist
	Albums  []Album
	Songs   []MediaFile
}

// SearchRepository provides search operations.
type SearchRepository struct {
	db *pgxpool.Pool
}

// NewSearchRepository creates a new search repository.
func NewSearchRepository(db *pgxpool.Pool) *SearchRepository {
	return &SearchRepository{db: db}
}

// Search performs a combined search across artists, albums, and songs.
func (r *SearchRepository) Search(ctx context.Context, query string, artistCount, albumCount, songCount int) (*SearchResult, error) {
	result := &SearchResult{}

	// Search artists
	artistQuery := `
		SELECT id, name, cover_art_path, album_count, folder_id
		FROM artists
		WHERE is_present = true
		  AND (name ILIKE '%' || $1 || '%' OR name % $1)
		ORDER BY similarity(name, $1) DESC
		LIMIT $2
	`
	rows, err := r.db.Query(ctx, artistQuery, query, artistCount)
	if err != nil {
		return nil, fmt.Errorf("search artists: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var a Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.CoverArtPath, &a.AlbumCount, &a.FolderID); err != nil {
			return nil, fmt.Errorf("scan artist: %w", err)
		}
		result.Artists = append(result.Artists, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Search albums
	albumQuery := `
		SELECT id, path, name, artist, song_count, duration_seconds,
		       cover_art_path, year, genre, play_count, folder_id,
		       EXTRACT(EPOCH FROM last_scanned_at) * 1000
		FROM albums
		WHERE is_present = true
		  AND (name ILIKE '%' || $1 || '%' OR name % $1 OR artist ILIKE '%' || $1 || '%')
		ORDER BY similarity(name, $1) DESC
		LIMIT $2
	`
	albumRows, err := r.db.Query(ctx, albumQuery, query, albumCount)
	if err != nil {
		return nil, fmt.Errorf("search albums: %w", err)
	}
	defer albumRows.Close()

	for albumRows.Next() {
		var a Album
		var lastScanned *float64
		if err := albumRows.Scan(
			&a.ID, &a.Path, &a.Name, &a.Artist, &a.SongCount, &a.Duration,
			&a.CoverArtPath, &a.Year, &a.Genre, &a.PlayCount, &a.FolderID, &lastScanned,
		); err != nil {
			return nil, fmt.Errorf("scan album: %w", err)
		}
		if lastScanned != nil {
			ms := int64(*lastScanned)
			a.LastScannedAt = &ms
		}
		result.Albums = append(result.Albums, a)
	}
	if err := albumRows.Err(); err != nil {
		return nil, err
	}

	// Search songs using full-text search
	songQuery := `
		SELECT id, path, folder_id, media_type, format, title, album, artist,
		       album_artist, disc_number, track_number, year, genre, bit_rate,
		       is_variable_bit_rate, duration_seconds, file_size, width, height,
		       cover_art_path, parent_path, play_count, comment, is_present,
		       created_at, changed_at, last_scanned_at
		FROM media_files
		WHERE is_present = true AND media_type != 'directory'
		  AND search_vector @@ plainto_tsquery('english', $1)
		ORDER BY ts_rank(search_vector, plainto_tsquery('english', $1)) DESC
		LIMIT $2
	`
	songRows, err := r.db.Query(ctx, songQuery, query, songCount)
	if err != nil {
		return nil, fmt.Errorf("search songs: %w", err)
	}
	defer songRows.Close()

	for songRows.Next() {
		var mf MediaFile
		var changedAt, lastScannedAt *interface{}
		if err := songRows.Scan(
			&mf.ID, &mf.Path, &mf.FolderID, &mf.MediaType, &mf.Format, &mf.Title, &mf.Album, &mf.Artist,
			&mf.AlbumArtist, &mf.DiscNumber, &mf.TrackNumber, &mf.Year, &mf.Genre, &mf.BitRate,
			&mf.IsVariableBitRate, &mf.Duration, &mf.FileSize, &mf.Width, &mf.Height,
			&mf.CoverArtPath, &mf.ParentPath, &mf.PlayCount, &mf.Comment, &mf.IsPresent,
			&mf.CreatedAt, &changedAt, &lastScannedAt,
		); err != nil {
			return nil, fmt.Errorf("scan song: %w", err)
		}
		result.Songs = append(result.Songs, mf)
	}

	return result, songRows.Err()
}
