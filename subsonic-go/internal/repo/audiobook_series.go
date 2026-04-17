package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AudiobookSeries struct {
	ID          int64
	Name        string
	Description string
	BookCount   int
	IsPresent   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type AudiobookSeriesRepository struct {
	db *pgxpool.Pool
}

func NewAudiobookSeriesRepository(db *pgxpool.Pool) *AudiobookSeriesRepository {
	return &AudiobookSeriesRepository{db: db}
}

func (r *AudiobookSeriesRepository) GetByID(ctx context.Context, id int64) (*AudiobookSeries, error) {
	query := `
		SELECT id, name, COALESCE(description, ''), book_count, is_present, created_at, updated_at
		FROM audiobook_series WHERE id = $1 AND is_present = true
	`
	var s AudiobookSeries
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.Name, &s.Description, &s.BookCount, &s.IsPresent, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get audiobook series by id: %w", err)
	}
	return &s, nil
}

func (r *AudiobookSeriesRepository) GetByName(ctx context.Context, name string) (*AudiobookSeries, error) {
	query := `
		SELECT id, name, COALESCE(description, ''), book_count, is_present, created_at, updated_at
		FROM audiobook_series WHERE name = $1 AND is_present = true
	`
	var s AudiobookSeries
	err := r.db.QueryRow(ctx, query, name).Scan(
		&s.ID, &s.Name, &s.Description, &s.BookCount, &s.IsPresent, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get audiobook series by name: %w", err)
	}
	return &s, nil
}

func (r *AudiobookSeriesRepository) GetAll(ctx context.Context) ([]AudiobookSeries, error) {
	query := `
		SELECT id, name, COALESCE(description, ''), book_count, is_present, created_at, updated_at
		FROM audiobook_series WHERE is_present = true
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get all audiobook series: %w", err)
	}
	defer rows.Close()

	var series []AudiobookSeries
	for rows.Next() {
		var s AudiobookSeries
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Description, &s.BookCount, &s.IsPresent, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan audiobook series: %w", err)
		}
		series = append(series, s)
	}
	return series, rows.Err()
}

func (r *AudiobookSeriesRepository) Upsert(ctx context.Context, s *AudiobookSeries) (int64, error) {
	query := `
		INSERT INTO audiobook_series (name, description)
		VALUES ($1, $2)
		ON CONFLICT (name) DO UPDATE SET
			description = COALESCE(EXCLUDED.description, audiobook_series.description),
			updated_at = NOW(),
			is_present = true
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query, s.Name, s.Description).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert audiobook series: %w", err)
	}
	return id, nil
}

func (r *AudiobookSeriesRepository) UpdateBookCount(ctx context.Context, seriesID int64) error {
	query := `
		UPDATE audiobook_series
		SET book_count = (
			SELECT COUNT(*) FROM audiobooks WHERE series_id = $1 AND is_present = true
		), updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, seriesID)
	if err != nil {
		return fmt.Errorf("update audiobook series book count: %w", err)
	}
	return nil
}
