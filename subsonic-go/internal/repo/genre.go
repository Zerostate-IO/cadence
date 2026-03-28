package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Genre represents a music genre.
type Genre struct {
	ID         int64
	Name       string
	SongCount  int
	AlbumCount int
}

// GenreRepository provides access to genre data.
type GenreRepository struct {
	db *pgxpool.Pool
}

// NewGenreRepository creates a new genre repository.
func NewGenreRepository(db *pgxpool.Pool) *GenreRepository {
	return &GenreRepository{db: db}
}

// GetAll returns all genres with song and album counts.
func (r *GenreRepository) GetAll(ctx context.Context) ([]Genre, error) {
	query := `
		SELECT id, name, song_count, album_count
		FROM genres
		WHERE song_count > 0 OR album_count > 0
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query genres: %w", err)
	}
	defer rows.Close()

	var genres []Genre
	for rows.Next() {
		var g Genre
		if err := rows.Scan(&g.ID, &g.Name, &g.SongCount, &g.AlbumCount); err != nil {
			return nil, fmt.Errorf("scan genre: %w", err)
		}
		genres = append(genres, g)
	}
	return genres, rows.Err()
}

// GetByName returns a genre by name.
func (r *GenreRepository) GetByName(ctx context.Context, name string) (*Genre, error) {
	query := `
		SELECT id, name, song_count, album_count
		FROM genres
		WHERE name = $1
	`
	var g Genre
	err := r.db.QueryRow(ctx, query, name).Scan(&g.ID, &g.Name, &g.SongCount, &g.AlbumCount)
	if err != nil {
		return nil, fmt.Errorf("get genre by name: %w", err)
	}
	return &g, nil
}
