package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Share struct {
	ID            int64
	Name          string
	Description   string
	Username      string
	CreatedAt     time.Time
	ExpiresAt     *time.Time
	LastVisitedAt *time.Time
	VisitCount    int
}

type ShareFile struct {
	ID      int64
	ShareID int64
	Path    string
}

type ShareRepository struct {
	db *pgxpool.Pool
}

func NewShareRepository(db *pgxpool.Pool) *ShareRepository {
	return &ShareRepository{db: db}
}

func (r *ShareRepository) GetByID(ctx context.Context, id int64) (*Share, error) {
	query := `
		SELECT id, name, description, username, created_at, expires_at, last_visited_at, visit_count
		FROM shares WHERE id = $1
	`
	var s Share
	var expiresAt, lastVisitedAt *time.Time
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.Name, &s.Description, &s.Username, &s.CreatedAt, &expiresAt, &lastVisitedAt, &s.VisitCount,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get share by id: %w", err)
	}
	s.ExpiresAt = expiresAt
	s.LastVisitedAt = lastVisitedAt
	return &s, nil
}

func (r *ShareRepository) GetByName(ctx context.Context, name string) (*Share, error) {
	query := `
		SELECT id, name, description, username, created_at, expires_at, last_visited_at, visit_count
		FROM shares WHERE name = $1
	`
	var s Share
	var expiresAt, lastVisitedAt *time.Time
	err := r.db.QueryRow(ctx, query, name).Scan(
		&s.ID, &s.Name, &s.Description, &s.Username, &s.CreatedAt, &expiresAt, &lastVisitedAt, &s.VisitCount,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get share by name: %w", err)
	}
	s.ExpiresAt = expiresAt
	s.LastVisitedAt = lastVisitedAt
	return &s, nil
}

func (r *ShareRepository) GetByUsername(ctx context.Context, username string) ([]Share, error) {
	query := `
		SELECT id, name, description, username, created_at, expires_at, last_visited_at, visit_count
		FROM shares WHERE username = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query, username)
	if err != nil {
		return nil, fmt.Errorf("get shares by username: %w", err)
	}
	defer rows.Close()

	var shares []Share
	for rows.Next() {
		var s Share
		var expiresAt, lastVisitedAt *time.Time
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Description, &s.Username, &s.CreatedAt, &expiresAt, &lastVisitedAt, &s.VisitCount,
		); err != nil {
			return nil, fmt.Errorf("scan share: %w", err)
		}
		s.ExpiresAt = expiresAt
		s.LastVisitedAt = lastVisitedAt
		shares = append(shares, s)
	}
	return shares, rows.Err()
}

func (r *ShareRepository) GetAll(ctx context.Context) ([]Share, error) {
	query := `
		SELECT id, name, description, username, created_at, expires_at, last_visited_at, visit_count
		FROM shares ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get all shares: %w", err)
	}
	defer rows.Close()

	var shares []Share
	for rows.Next() {
		var s Share
		var expiresAt, lastVisitedAt *time.Time
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Description, &s.Username, &s.CreatedAt, &expiresAt, &lastVisitedAt, &s.VisitCount,
		); err != nil {
			return nil, fmt.Errorf("scan share: %w", err)
		}
		s.ExpiresAt = expiresAt
		s.LastVisitedAt = lastVisitedAt
		shares = append(shares, s)
	}
	return shares, rows.Err()
}

func (r *ShareRepository) Create(ctx context.Context, s *Share) (int64, error) {
	query := `
		INSERT INTO shares (name, description, username, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query,
		s.Name, s.Description, s.Username, s.ExpiresAt,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create share: %w", err)
	}
	return id, nil
}

func (r *ShareRepository) Update(ctx context.Context, s *Share) error {
	query := `
		UPDATE shares 
		SET name = $2, description = $3, expires_at = $4
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		s.ID, s.Name, s.Description, s.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("update share: %w", err)
	}
	return nil
}

func (r *ShareRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `DELETE FROM shares WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete share: %w", err)
	}
	return nil
}

func (r *ShareRepository) RecordVisit(ctx context.Context, id int64) error {
	query := `
		UPDATE shares 
		SET visit_count = visit_count + 1, last_visited_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("record share visit: %w", err)
	}
	return nil
}

func (r *ShareRepository) GetFiles(ctx context.Context, shareID int64) ([]ShareFile, error) {
	query := `
		SELECT id, share_id, path
		FROM share_files
		WHERE share_id = $1
	`
	rows, err := r.db.Query(ctx, query, shareID)
	if err != nil {
		return nil, fmt.Errorf("get share files: %w", err)
	}
	defer rows.Close()

	var files []ShareFile
	for rows.Next() {
		var sf ShareFile
		if err := rows.Scan(&sf.ID, &sf.ShareID, &sf.Path); err != nil {
			return nil, fmt.Errorf("scan share file: %w", err)
		}
		files = append(files, sf)
	}
	return files, rows.Err()
}

func (r *ShareRepository) AddFile(ctx context.Context, shareID int64, path string) error {
	query := `INSERT INTO share_files (share_id, path) VALUES ($1, $2)`
	_, err := r.db.Exec(ctx, query, shareID, path)
	if err != nil {
		return fmt.Errorf("add share file: %w", err)
	}
	return nil
}

func (r *ShareRepository) SetFiles(ctx context.Context, shareID int64, paths []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM share_files WHERE share_id = $1`, shareID); err != nil {
		return fmt.Errorf("clear existing files: %w", err)
	}

	for _, path := range paths {
		if _, err := tx.Exec(ctx,
			`INSERT INTO share_files (share_id, path) VALUES ($1, $2)`,
			shareID, path,
		); err != nil {
			return fmt.Errorf("insert share file: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *ShareRepository) ClearFiles(ctx context.Context, shareID int64) error {
	_, err := r.db.Exec(ctx, `DELETE FROM share_files WHERE share_id = $1`, shareID)
	if err != nil {
		return fmt.Errorf("clear share files: %w", err)
	}
	return nil
}
