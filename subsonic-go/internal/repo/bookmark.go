package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Bookmark struct {
	ID             int64
	MediaFileID    int64
	Username       string
	PositionMillis int64
	Comment        string
	CreatedAt      time.Time
	ChangedAt      time.Time
}

type BookmarkRepository struct {
	db *pgxpool.Pool
}

func NewBookmarkRepository(db *pgxpool.Pool) *BookmarkRepository {
	return &BookmarkRepository{db: db}
}

func (r *BookmarkRepository) GetByID(ctx context.Context, id int64) (*Bookmark, error) {
	query := `
		SELECT id, media_file_id, username, position_millis, comment, created_at, changed_at
		FROM bookmarks WHERE id = $1
	`
	var b Bookmark
	err := r.db.QueryRow(ctx, query, id).Scan(
		&b.ID, &b.MediaFileID, &b.Username, &b.PositionMillis, &b.Comment, &b.CreatedAt, &b.ChangedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get bookmark by id: %w", err)
	}
	return &b, nil
}

func (r *BookmarkRepository) GetByUsername(ctx context.Context, username string) ([]Bookmark, error) {
	query := `
		SELECT id, media_file_id, username, position_millis, comment, created_at, changed_at
		FROM bookmarks WHERE username = $1
		ORDER BY changed_at DESC
	`
	rows, err := r.db.Query(ctx, query, username)
	if err != nil {
		return nil, fmt.Errorf("get bookmarks by username: %w", err)
	}
	defer rows.Close()

	var bookmarks []Bookmark
	for rows.Next() {
		var b Bookmark
		if err := rows.Scan(
			&b.ID, &b.MediaFileID, &b.Username, &b.PositionMillis, &b.Comment, &b.CreatedAt, &b.ChangedAt,
		); err != nil {
			return nil, fmt.Errorf("scan bookmark: %w", err)
		}
		bookmarks = append(bookmarks, b)
	}
	return bookmarks, rows.Err()
}

func (r *BookmarkRepository) GetByMediaFile(ctx context.Context, username string, mediaFileID int64) (*Bookmark, error) {
	query := `
		SELECT id, media_file_id, username, position_millis, comment, created_at, changed_at
		FROM bookmarks WHERE username = $1 AND media_file_id = $2
	`
	var b Bookmark
	err := r.db.QueryRow(ctx, query, username, mediaFileID).Scan(
		&b.ID, &b.MediaFileID, &b.Username, &b.PositionMillis, &b.Comment, &b.CreatedAt, &b.ChangedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get bookmark by media file: %w", err)
	}
	return &b, nil
}

func (r *BookmarkRepository) Create(ctx context.Context, b *Bookmark) (int64, error) {
	query := `
		INSERT INTO bookmarks (media_file_id, username, position_millis, comment)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query,
		b.MediaFileID, b.Username, b.PositionMillis, b.Comment,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create bookmark: %w", err)
	}
	return id, nil
}

func (r *BookmarkRepository) Update(ctx context.Context, b *Bookmark) error {
	query := `
		UPDATE bookmarks 
		SET position_millis = $3, comment = $4, changed_at = NOW()
		WHERE username = $1 AND media_file_id = $2
	`
	_, err := r.db.Exec(ctx, query,
		b.Username, b.MediaFileID, b.PositionMillis, b.Comment,
	)
	if err != nil {
		return fmt.Errorf("update bookmark: %w", err)
	}
	return nil
}

func (r *BookmarkRepository) Upsert(ctx context.Context, b *Bookmark) (int64, error) {
	query := `
		INSERT INTO bookmarks (media_file_id, username, position_millis, comment)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (media_file_id, username) 
		DO UPDATE SET position_millis = EXCLUDED.position_millis, comment = EXCLUDED.comment, changed_at = NOW()
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query,
		b.MediaFileID, b.Username, b.PositionMillis, b.Comment,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert bookmark: %w", err)
	}
	return id, nil
}

func (r *BookmarkRepository) Delete(ctx context.Context, username string, mediaFileID int64) error {
	query := `DELETE FROM bookmarks WHERE username = $1 AND media_file_id = $2`
	_, err := r.db.Exec(ctx, query, username, mediaFileID)
	if err != nil {
		return fmt.Errorf("delete bookmark: %w", err)
	}
	return nil
}

func (r *BookmarkRepository) DeleteByID(ctx context.Context, id int64) error {
	query := `DELETE FROM bookmarks WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete bookmark: %w", err)
	}
	return nil
}
