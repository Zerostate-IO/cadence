package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AudiobookChapter struct {
	ID                int64
	AudiobookID       int64
	MediaFileID       *int64
	ChapterNumber     int
	Title             string
	StartOffsetMillis int64
	DurationMillis    *int64
	CreatedAt         time.Time
}

type AudiobookChapterRepository struct {
	db *pgxpool.Pool
}

func NewAudiobookChapterRepository(db *pgxpool.Pool) *AudiobookChapterRepository {
	return &AudiobookChapterRepository{db: db}
}

func (r *AudiobookChapterRepository) GetByAudiobookID(ctx context.Context, audiobookID int64) ([]AudiobookChapter, error) {
	query := `
		SELECT id, audiobook_id, media_file_id, chapter_number,
		       COALESCE(title, ''), start_offset_millis, duration_millis, created_at
		FROM audiobook_chapters
		WHERE audiobook_id = $1
		ORDER BY chapter_number
	`
	rows, err := r.db.Query(ctx, query, audiobookID)
	if err != nil {
		return nil, fmt.Errorf("get chapters by audiobook id: %w", err)
	}
	defer rows.Close()

	var chapters []AudiobookChapter
	for rows.Next() {
		var ch AudiobookChapter
		if err := rows.Scan(
			&ch.ID, &ch.AudiobookID, &ch.MediaFileID, &ch.ChapterNumber,
			&ch.Title, &ch.StartOffsetMillis, &ch.DurationMillis, &ch.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan audiobook chapter: %w", err)
		}
		chapters = append(chapters, ch)
	}
	return chapters, rows.Err()
}

func (r *AudiobookChapterRepository) GetByID(ctx context.Context, id int64) (*AudiobookChapter, error) {
	query := `
		SELECT id, audiobook_id, media_file_id, chapter_number,
		       COALESCE(title, ''), start_offset_millis, duration_millis, created_at
		FROM audiobook_chapters WHERE id = $1
	`
	var ch AudiobookChapter
	err := r.db.QueryRow(ctx, query, id).Scan(
		&ch.ID, &ch.AudiobookID, &ch.MediaFileID, &ch.ChapterNumber,
		&ch.Title, &ch.StartOffsetMillis, &ch.DurationMillis, &ch.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get audiobook chapter by id: %w", err)
	}
	return &ch, nil
}

func (r *AudiobookChapterRepository) GetByNumber(ctx context.Context, audiobookID int64, chapterNumber int) (*AudiobookChapter, error) {
	query := `
		SELECT id, audiobook_id, media_file_id, chapter_number,
		       COALESCE(title, ''), start_offset_millis, duration_millis, created_at
		FROM audiobook_chapters WHERE audiobook_id = $1 AND chapter_number = $2
	`
	var ch AudiobookChapter
	err := r.db.QueryRow(ctx, query, audiobookID, chapterNumber).Scan(
		&ch.ID, &ch.AudiobookID, &ch.MediaFileID, &ch.ChapterNumber,
		&ch.Title, &ch.StartOffsetMillis, &ch.DurationMillis, &ch.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get audiobook chapter by number: %w", err)
	}
	return &ch, nil
}

func (r *AudiobookChapterRepository) Create(ctx context.Context, ch *AudiobookChapter) (int64, error) {
	query := `
		INSERT INTO audiobook_chapters (audiobook_id, media_file_id, chapter_number, title, start_offset_millis, duration_millis)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query,
		ch.AudiobookID, ch.MediaFileID, ch.ChapterNumber,
		strOrNull(ch.Title), ch.StartOffsetMillis, ch.DurationMillis,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create audiobook chapter: %w", err)
	}
	return id, nil
}

func (r *AudiobookChapterRepository) Upsert(ctx context.Context, ch *AudiobookChapter) (int64, error) {
	query := `
		INSERT INTO audiobook_chapters (audiobook_id, media_file_id, chapter_number, title, start_offset_millis, duration_millis)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (audiobook_id, chapter_number) DO UPDATE SET
			media_file_id = EXCLUDED.media_file_id,
			title = EXCLUDED.title,
			start_offset_millis = EXCLUDED.start_offset_millis,
			duration_millis = EXCLUDED.duration_millis
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query,
		ch.AudiobookID, ch.MediaFileID, ch.ChapterNumber,
		strOrNull(ch.Title), ch.StartOffsetMillis, ch.DurationMillis,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert audiobook chapter: %w", err)
	}
	return id, nil
}

func (r *AudiobookChapterRepository) DeleteByAudiobookID(ctx context.Context, audiobookID int64) error {
	query := `DELETE FROM audiobook_chapters WHERE audiobook_id = $1`
	_, err := r.db.Exec(ctx, query, audiobookID)
	if err != nil {
		return fmt.Errorf("delete audiobook chapters: %w", err)
	}
	return nil
}

func (r *AudiobookChapterRepository) CountByAudiobookID(ctx context.Context, audiobookID int64) (int, error) {
	var count int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM audiobook_chapters WHERE audiobook_id = $1`,
		audiobookID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count audiobook chapters: %w", err)
	}
	return count, nil
}
