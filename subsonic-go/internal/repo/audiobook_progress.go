package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AudiobookProgress struct {
	ID                  int64
	AudiobookID         int64
	Username            string
	CurrentChapterID    *int64
	CurrentMediaFileID  *int64
	PositionMillis      int64
	TotalListenedMillis int64
	IsFinished          bool
	LastPlayedAt        *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type AudiobookProgressRepository struct {
	db *pgxpool.Pool
}

func NewAudiobookProgressRepository(db *pgxpool.Pool) *AudiobookProgressRepository {
	return &AudiobookProgressRepository{db: db}
}

func (r *AudiobookProgressRepository) GetByID(ctx context.Context, id int64) (*AudiobookProgress, error) {
	query := `
		SELECT id, audiobook_id, username, current_chapter_id, current_media_file_id,
		       position_millis, total_listened_millis, is_finished, last_played_at, created_at, updated_at
		FROM audiobook_progress WHERE id = $1
	`
	return r.scanOne(ctx, query, id)
}

func (r *AudiobookProgressRepository) GetByUserAndAudiobook(ctx context.Context, username string, audiobookID int64) (*AudiobookProgress, error) {
	query := `
		SELECT id, audiobook_id, username, current_chapter_id, current_media_file_id,
		       position_millis, total_listened_millis, is_finished, last_played_at, created_at, updated_at
		FROM audiobook_progress WHERE username = $1 AND audiobook_id = $2
	`
	return r.scanOne(ctx, query, username, audiobookID)
}

func (r *AudiobookProgressRepository) GetByUsername(ctx context.Context, username string) ([]AudiobookProgress, error) {
	query := `
		SELECT id, audiobook_id, username, current_chapter_id, current_media_file_id,
		       position_millis, total_listened_millis, is_finished, last_played_at, created_at, updated_at
		FROM audiobook_progress WHERE username = $1
		ORDER BY last_played_at DESC NULLS LAST, updated_at DESC
	`
	return r.scanMany(ctx, query, username)
}

func (r *AudiobookProgressRepository) GetInProgressByUsername(ctx context.Context, username string) ([]AudiobookProgress, error) {
	query := `
		SELECT id, audiobook_id, username, current_chapter_id, current_media_file_id,
		       position_millis, total_listened_millis, is_finished, last_played_at, created_at, updated_at
		FROM audiobook_progress WHERE username = $1 AND is_finished = false
		ORDER BY last_played_at DESC NULLS LAST, updated_at DESC
	`
	return r.scanMany(ctx, query, username)
}

func (r *AudiobookProgressRepository) Upsert(ctx context.Context, p *AudiobookProgress) (int64, error) {
	query := `
		INSERT INTO audiobook_progress (
			audiobook_id, username, current_chapter_id, current_media_file_id,
			position_millis, total_listened_millis, is_finished, last_played_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		ON CONFLICT (audiobook_id, username) DO UPDATE SET
			current_chapter_id = EXCLUDED.current_chapter_id,
			current_media_file_id = EXCLUDED.current_media_file_id,
			position_millis = EXCLUDED.position_millis,
			total_listened_millis = EXCLUDED.total_listened_millis,
			is_finished = EXCLUDED.is_finished,
			last_played_at = NOW(),
			updated_at = NOW()
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query,
		p.AudiobookID, p.Username, p.CurrentChapterID, p.CurrentMediaFileID,
		p.PositionMillis, p.TotalListenedMillis, p.IsFinished,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert audiobook progress: %w", err)
	}
	return id, nil
}

func (r *AudiobookProgressRepository) UpdateChapterProgress(ctx context.Context, username string, audiobookID int64, chapterID *int64, mediaFileID *int64, positionMillis int64) error {
	query := `
		UPDATE audiobook_progress SET
			current_chapter_id = $3,
			current_media_file_id = $4,
			position_millis = $5,
			last_played_at = NOW(),
			updated_at = NOW()
		WHERE username = $1 AND audiobook_id = $2
	`
	_, err := r.db.Exec(ctx, query, username, audiobookID, chapterID, mediaFileID, positionMillis)
	if err != nil {
		return fmt.Errorf("update audiobook chapter progress: %w", err)
	}
	return nil
}

func (r *AudiobookProgressRepository) MarkFinished(ctx context.Context, username string, audiobookID int64) error {
	query := `
		UPDATE audiobook_progress SET
			is_finished = true,
			last_played_at = NOW(),
			updated_at = NOW()
		WHERE username = $1 AND audiobook_id = $2
	`
	_, err := r.db.Exec(ctx, query, username, audiobookID)
	if err != nil {
		return fmt.Errorf("mark audiobook finished: %w", err)
	}
	return nil
}

func (r *AudiobookProgressRepository) Delete(ctx context.Context, username string, audiobookID int64) error {
	query := `DELETE FROM audiobook_progress WHERE username = $1 AND audiobook_id = $2`
	_, err := r.db.Exec(ctx, query, username, audiobookID)
	if err != nil {
		return fmt.Errorf("delete audiobook progress: %w", err)
	}
	return nil
}

func (r *AudiobookProgressRepository) scanOne(ctx context.Context, query string, args ...interface{}) (*AudiobookProgress, error) {
	var p AudiobookProgress
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&p.ID, &p.AudiobookID, &p.Username, &p.CurrentChapterID, &p.CurrentMediaFileID,
		&p.PositionMillis, &p.TotalListenedMillis, &p.IsFinished, &p.LastPlayedAt,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan audiobook progress: %w", err)
	}
	return &p, nil
}

func (r *AudiobookProgressRepository) scanMany(ctx context.Context, query string, args ...interface{}) ([]AudiobookProgress, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query audiobook progress: %w", err)
	}
	defer rows.Close()

	var progress []AudiobookProgress
	for rows.Next() {
		var p AudiobookProgress
		if err := rows.Scan(
			&p.ID, &p.AudiobookID, &p.Username, &p.CurrentChapterID, &p.CurrentMediaFileID,
			&p.PositionMillis, &p.TotalListenedMillis, &p.IsFinished, &p.LastPlayedAt,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan audiobook progress: %w", err)
		}
		progress = append(progress, p)
	}
	return progress, rows.Err()
}
