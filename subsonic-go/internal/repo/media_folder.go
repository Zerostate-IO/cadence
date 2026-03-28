package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MediaFolder represents a music folder configuration.
type MediaFolder struct {
	ID        int64
	Path      string
	Name      string
	IsEnabled bool
}

// MediaFolderRepository provides access to media folder data.
type MediaFolderRepository struct {
	db *pgxpool.Pool
}

// NewMediaFolderRepository creates a new media folder repository.
func NewMediaFolderRepository(db *pgxpool.Pool) *MediaFolderRepository {
	return &MediaFolderRepository{db: db}
}

// GetAll returns all enabled media folders.
func (r *MediaFolderRepository) GetAll(ctx context.Context) ([]MediaFolder, error) {
	query := `
		SELECT id, path, name, is_enabled
		FROM media_folders
		WHERE is_enabled = true
		ORDER BY id
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query media folders: %w", err)
	}
	defer rows.Close()

	var folders []MediaFolder
	for rows.Next() {
		var f MediaFolder
		if err := rows.Scan(&f.ID, &f.Path, &f.Name, &f.IsEnabled); err != nil {
			return nil, fmt.Errorf("scan media folder: %w", err)
		}
		folders = append(folders, f)
	}
	return folders, rows.Err()
}

// GetByUserID returns all media folders accessible to the specified user.
func (r *MediaFolderRepository) GetByUserID(ctx context.Context, username string) ([]MediaFolder, error) {
	query := `
		SELECT DISTINCT mf.id, mf.path, mf.name, mf.is_enabled
		FROM media_folders mf
		LEFT JOIN media_folder_users mfu ON mf.id = mfu.media_folder_id
		WHERE mf.is_enabled = true
		  AND (mfu.username IS NULL OR mfu.username = $1)
		ORDER BY mf.id
	`
	rows, err := r.db.Query(ctx, query, username)
	if err != nil {
		return nil, fmt.Errorf("query user media folders: %w", err)
	}
	defer rows.Close()

	var folders []MediaFolder
	for rows.Next() {
		var f MediaFolder
		if err := rows.Scan(&f.ID, &f.Path, &f.Name, &f.IsEnabled); err != nil {
			return nil, fmt.Errorf("scan media folder: %w", err)
		}
		folders = append(folders, f)
	}
	return folders, rows.Err()
}

// GetByID returns a media folder by ID.
func (r *MediaFolderRepository) GetByID(ctx context.Context, id int64) (*MediaFolder, error) {
	query := `
		SELECT id, path, name, is_enabled
		FROM media_folders
		WHERE id = $1
	`
	var f MediaFolder
	err := r.db.QueryRow(ctx, query, id).Scan(&f.ID, &f.Path, &f.Name, &f.IsEnabled)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get media folder by id: %w", err)
	}
	return &f, nil
}
