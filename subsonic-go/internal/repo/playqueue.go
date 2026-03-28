package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PlayQueue struct {
	ID             int64
	Username       string
	CurrentMediaID int64
	PositionMillis int64
	ChangedAt      time.Time
	ChangedBy      string
}

type PlayQueueItem struct {
	ID          int64
	PlayQueueID int64
	MediaFileID int64
	Position    int
}

type PlayQueueRepository struct {
	db *pgxpool.Pool
}

func NewPlayQueueRepository(db *pgxpool.Pool) *PlayQueueRepository {
	return &PlayQueueRepository{db: db}
}

func (r *PlayQueueRepository) GetByUsername(ctx context.Context, username string) (*PlayQueue, []PlayQueueItem, error) {
	var pq PlayQueue
	err := r.db.QueryRow(ctx, `
		SELECT id, username, current_media_id, position_millis, changed_at, changed_by
		FROM play_queues WHERE username = $1
	`, username).Scan(
		&pq.ID, &pq.Username, &pq.CurrentMediaID, &pq.PositionMillis, &pq.ChangedAt, &pq.ChangedBy,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("get play queue by username: %w", err)
	}

	items, err := r.GetItems(ctx, pq.ID)
	if err != nil {
		return nil, nil, err
	}

	return &pq, items, nil
}

func (r *PlayQueueRepository) GetItems(ctx context.Context, playQueueID int64) ([]PlayQueueItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, play_queue_id, media_file_id, position
		FROM play_queue_items
		WHERE play_queue_id = $1
		ORDER BY position
	`, playQueueID)
	if err != nil {
		return nil, fmt.Errorf("get play queue items: %w", err)
	}
	defer rows.Close()

	var items []PlayQueueItem
	for rows.Next() {
		var item PlayQueueItem
		if err := rows.Scan(&item.ID, &item.PlayQueueID, &item.MediaFileID, &item.Position); err != nil {
			return nil, fmt.Errorf("scan play queue item: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PlayQueueRepository) Save(ctx context.Context, pq *PlayQueue, mediaFileIDs []int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var existingID int64
	err = tx.QueryRow(ctx, `SELECT id FROM play_queues WHERE username = $1`, pq.Username).Scan(&existingID)
	if err != nil && err != pgx.ErrNoRows {
		return fmt.Errorf("check existing play queue: %w", err)
	}

	if existingID > 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE play_queues 
			SET current_media_id = $2, position_millis = $3, changed_at = NOW(), changed_by = $4
			WHERE id = $1
		`, existingID, pq.CurrentMediaID, pq.PositionMillis, pq.ChangedBy); err != nil {
			return fmt.Errorf("update play queue: %w", err)
		}

		if _, err := tx.Exec(ctx, `DELETE FROM play_queue_items WHERE play_queue_id = $1`, existingID); err != nil {
			return fmt.Errorf("clear play queue items: %w", err)
		}

		for i, mediaFileID := range mediaFileIDs {
			if _, err := tx.Exec(ctx,
				`INSERT INTO play_queue_items (play_queue_id, media_file_id, position) VALUES ($1, $2, $3)`,
				existingID, mediaFileID, i,
			); err != nil {
				return fmt.Errorf("insert play queue item: %w", err)
			}
		}
		pq.ID = existingID
	} else {
		err = tx.QueryRow(ctx, `
			INSERT INTO play_queues (username, current_media_id, position_millis, changed_by)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`, pq.Username, pq.CurrentMediaID, pq.PositionMillis, pq.ChangedBy).Scan(&pq.ID)
		if err != nil {
			return fmt.Errorf("create play queue: %w", err)
		}

		for i, mediaFileID := range mediaFileIDs {
			if _, err := tx.Exec(ctx,
				`INSERT INTO play_queue_items (play_queue_id, media_file_id, position) VALUES ($1, $2, $3)`,
				pq.ID, mediaFileID, i,
			); err != nil {
				return fmt.Errorf("insert play queue item: %w", err)
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *PlayQueueRepository) Delete(ctx context.Context, username string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM play_queues WHERE username = $1`, username)
	if err != nil {
		return fmt.Errorf("delete play queue: %w", err)
	}
	return nil
}
