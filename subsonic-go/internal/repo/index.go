package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// IndexEntry represents an indexed artist entry.
type IndexEntry struct {
	Name    string
	Artists []Artist
}

// Indexes represents the indexed library structure.
type Indexes struct {
	LastModified    int64
	IgnoredArticles string
	Indexes         []IndexEntry
	Children        []MediaFile
}

// IndexRepository provides index operations.
type IndexRepository struct {
	db *pgxpool.Pool
}

// NewIndexRepository creates a new index repository.
func NewIndexRepository(db *pgxpool.Pool) *IndexRepository {
	return &IndexRepository{db: db}
}

// GetIndexes returns the indexed structure of the library.
// If folderID is provided, only artists in that folder are returned.
func (r *IndexRepository) GetIndexes(ctx context.Context, folderID *int64) (*Indexes, error) {
	indexes := &Indexes{
		IgnoredArticles: "The El La Los Las Le Les",
	}

	// Get last modified time
	lastModQuery := `
		SELECT COALESCE(EXTRACT(EPOCH FROM MAX(last_scanned_at)) * 1000, 0)::bigint
		FROM artists
		WHERE is_present = true
	`
	if folderID != nil {
		lastModQuery += " AND folder_id = $1"
		if err := r.db.QueryRow(ctx, lastModQuery, *folderID).Scan(&indexes.LastModified); err != nil {
			return nil, fmt.Errorf("get last modified: %w", err)
		}
	} else {
		if err := r.db.QueryRow(ctx, lastModQuery).Scan(&indexes.LastModified); err != nil {
			return nil, fmt.Errorf("get last modified: %w", err)
		}
	}

	// Get artists grouped by first letter
	artistQuery := `
		SELECT id, name, cover_art_path, album_count, folder_id,
		       UPPER(SUBSTRING(TRIM(LEADING 'The El La Los Las Le Les ' FROM name), 1, 1)) as first_letter
		FROM artists
		WHERE is_present = true
	`
	args := []interface{}{}
	if folderID != nil {
		artistQuery += " AND folder_id = $1"
		args = append(args, *folderID)
	}
	artistQuery += " ORDER BY first_letter, name"

	rows, err := r.db.Query(ctx, artistQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("query artists for index: %w", err)
	}
	defer rows.Close()

	// Group artists by first letter
	indexMap := make(map[string][]Artist)
	var letters []string
	seenLetters := make(map[string]bool)

	for rows.Next() {
		var a Artist
		var firstLetter string
		if err := rows.Scan(&a.ID, &a.Name, &a.CoverArtPath, &a.AlbumCount, &a.FolderID, &firstLetter); err != nil {
			return nil, fmt.Errorf("scan artist: %w", err)
		}
		if firstLetter == "" {
			firstLetter = "#"
		}
		if !seenLetters[firstLetter] {
			letters = append(letters, firstLetter)
			seenLetters[firstLetter] = true
		}
		indexMap[firstLetter] = append(indexMap[firstLetter], a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Build indexes
	for _, letter := range letters {
		indexes.Indexes = append(indexes.Indexes, IndexEntry{
			Name:    letter,
			Artists: indexMap[letter],
		})
	}

	return indexes, nil
}
