package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Audiobook struct {
	ID              int64
	Title           string
	Author          string
	Narrator        string
	SeriesID        *int64
	SeriesPosition  string
	Description     string
	CoverArtPath    string
	DurationSeconds int
	FileCount       int
	ChapterCount    int
	Year            int
	Genre           string
	Format          string
	FolderID        *int64
	Path            string
	IsPresent       bool
	LastScannedAt   *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type AudiobookRepository struct {
	db *pgxpool.Pool
}

func NewAudiobookRepository(db *pgxpool.Pool) *AudiobookRepository {
	return &AudiobookRepository{db: db}
}

func (r *AudiobookRepository) GetByID(ctx context.Context, id int64) (*Audiobook, error) {
	query := `
		SELECT id, COALESCE(title, ''), COALESCE(author, ''), COALESCE(narrator, ''),
		       series_id, COALESCE(series_position, ''), COALESCE(description, ''),
		       COALESCE(cover_art_path, ''), duration_seconds, file_count, chapter_count,
		       COALESCE(year, 0), COALESCE(genre, ''), COALESCE(format, ''),
		       folder_id, COALESCE(path, ''), is_present, last_scanned_at, created_at, updated_at
		FROM audiobooks WHERE id = $1 AND is_present = true
	`
	return r.scanOne(ctx, query, id)
}

func (r *AudiobookRepository) GetByPath(ctx context.Context, path string) (*Audiobook, error) {
	query := `
		SELECT id, COALESCE(title, ''), COALESCE(author, ''), COALESCE(narrator, ''),
		       series_id, COALESCE(series_position, ''), COALESCE(description, ''),
		       COALESCE(cover_art_path, ''), duration_seconds, file_count, chapter_count,
		       COALESCE(year, 0), COALESCE(genre, ''), COALESCE(format, ''),
		       folder_id, COALESCE(path, ''), is_present, last_scanned_at, created_at, updated_at
		FROM audiobooks WHERE path = $1 AND is_present = true
	`
	return r.scanOne(ctx, query, path)
}

func (r *AudiobookRepository) GetAll(ctx context.Context) ([]Audiobook, error) {
	query := `
		SELECT id, COALESCE(title, ''), COALESCE(author, ''), COALESCE(narrator, ''),
		       series_id, COALESCE(series_position, ''), COALESCE(description, ''),
		       COALESCE(cover_art_path, ''), duration_seconds, file_count, chapter_count,
		       COALESCE(year, 0), COALESCE(genre, ''), COALESCE(format, ''),
		       folder_id, COALESCE(path, ''), is_present, last_scanned_at, created_at, updated_at
		FROM audiobooks WHERE is_present = true
		ORDER BY title
	`
	return r.scanMany(ctx, query)
}

func (r *AudiobookRepository) GetBySeriesID(ctx context.Context, seriesID int64) ([]Audiobook, error) {
	query := `
		SELECT id, COALESCE(title, ''), COALESCE(author, ''), COALESCE(narrator, ''),
		       series_id, COALESCE(series_position, ''), COALESCE(description, ''),
		       COALESCE(cover_art_path, ''), duration_seconds, file_count, chapter_count,
		       COALESCE(year, 0), COALESCE(genre, ''), COALESCE(format, ''),
		       folder_id, COALESCE(path, ''), is_present, last_scanned_at, created_at, updated_at
		FROM audiobooks WHERE series_id = $1 AND is_present = true
		ORDER BY series_position, title
	`
	return r.scanMany(ctx, query, seriesID)
}

func (r *AudiobookRepository) GetByNarrator(ctx context.Context, narrator string) ([]Audiobook, error) {
	query := `
		SELECT id, COALESCE(title, ''), COALESCE(author, ''), COALESCE(narrator, ''),
		       series_id, COALESCE(series_position, ''), COALESCE(description, ''),
		       COALESCE(cover_art_path, ''), duration_seconds, file_count, chapter_count,
		       COALESCE(year, 0), COALESCE(genre, ''), COALESCE(format, ''),
		       folder_id, COALESCE(path, ''), is_present, last_scanned_at, created_at, updated_at
		FROM audiobooks WHERE narrator = $1 AND is_present = true
		ORDER BY title
	`
	return r.scanMany(ctx, query, narrator)
}

func (r *AudiobookRepository) Create(ctx context.Context, a *Audiobook) (int64, error) {
	query := `
		INSERT INTO audiobooks (
			title, author, narrator, series_id, series_position, description,
			cover_art_path, duration_seconds, file_count, chapter_count,
			year, genre, format, folder_id, path, is_present, last_scanned_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, true, NOW()
		) RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query,
		a.Title, strOrNull(a.Author), strOrNull(a.Narrator), a.SeriesID,
		strOrNull(a.SeriesPosition), strOrNull(a.Description), strOrNull(a.CoverArtPath),
		a.DurationSeconds, a.FileCount, a.ChapterCount, intOrNull(a.Year),
		strOrNull(a.Genre), strOrNull(a.Format), a.FolderID, strOrNull(a.Path),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create audiobook: %w", err)
	}
	return id, nil
}

func (r *AudiobookRepository) Update(ctx context.Context, a *Audiobook) error {
	query := `
		UPDATE audiobooks SET
			title = $2, author = $3, narrator = $4, series_id = $5, series_position = $6,
			description = $7, cover_art_path = $8, duration_seconds = $9, file_count = $10,
			chapter_count = $11, year = $12, genre = $13, format = $14, folder_id = $15,
			path = $16, is_present = true, last_scanned_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		a.ID, a.Title, strOrNull(a.Author), strOrNull(a.Narrator), a.SeriesID,
		strOrNull(a.SeriesPosition), strOrNull(a.Description), strOrNull(a.CoverArtPath),
		a.DurationSeconds, a.FileCount, a.ChapterCount, intOrNull(a.Year),
		strOrNull(a.Genre), strOrNull(a.Format), a.FolderID, strOrNull(a.Path),
	)
	if err != nil {
		return fmt.Errorf("update audiobook: %w", err)
	}
	return nil
}

func (r *AudiobookRepository) UpsertByPath(ctx context.Context, a *Audiobook) (int64, error) {
	existing, err := r.GetByPath(ctx, a.Path)
	if err != nil {
		return 0, err
	}
	if existing != nil {
		a.ID = existing.ID
		return existing.ID, r.Update(ctx, a)
	}
	return r.Create(ctx, a)
}

func (r *AudiobookRepository) scanOne(ctx context.Context, query string, args ...interface{}) (*Audiobook, error) {
	var a Audiobook
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&a.ID, &a.Title, &a.Author, &a.Narrator,
		&a.SeriesID, &a.SeriesPosition, &a.Description,
		&a.CoverArtPath, &a.DurationSeconds, &a.FileCount, &a.ChapterCount,
		&a.Year, &a.Genre, &a.Format, &a.FolderID, &a.Path,
		&a.IsPresent, &a.LastScannedAt, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan audiobook: %w", err)
	}
	return &a, nil
}

func (r *AudiobookRepository) scanMany(ctx context.Context, query string, args ...interface{}) ([]Audiobook, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query audiobooks: %w", err)
	}
	defer rows.Close()

	var books []Audiobook
	for rows.Next() {
		var a Audiobook
		if err := rows.Scan(
			&a.ID, &a.Title, &a.Author, &a.Narrator,
			&a.SeriesID, &a.SeriesPosition, &a.Description,
			&a.CoverArtPath, &a.DurationSeconds, &a.FileCount, &a.ChapterCount,
			&a.Year, &a.Genre, &a.Format, &a.FolderID, &a.Path,
			&a.IsPresent, &a.LastScannedAt, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan audiobook: %w", err)
		}
		books = append(books, a)
	}
	return books, rows.Err()
}

func strOrNull(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func intOrNull(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
}
