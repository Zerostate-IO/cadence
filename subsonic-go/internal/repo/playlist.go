package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Playlist struct {
	ID              int64
	Username        string
	Name            string
	Comment         string
	IsPublic        bool
	FileCount       int
	DurationSeconds int
	CreatedAt       time.Time
	ChangedAt       time.Time
	ImportedFrom    string
}

type PlaylistFile struct {
	ID          int64
	PlaylistID  int64
	MediaFileID int64
	Position    int
}

type PlaylistRepository struct {
	db *pgxpool.Pool
}

func NewPlaylistRepository(db *pgxpool.Pool) *PlaylistRepository {
	return &PlaylistRepository{db: db}
}

func (r *PlaylistRepository) GetByID(ctx context.Context, id int64) (*Playlist, error) {
	query := `
		SELECT id, username, name, comment, is_public, file_count, duration_seconds,
		       created_at, changed_at, imported_from
		FROM playlists WHERE id = $1
	`
	var p Playlist
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.Username, &p.Name, &p.Comment, &p.IsPublic, &p.FileCount, &p.DurationSeconds,
		&p.CreatedAt, &p.ChangedAt, &p.ImportedFrom,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get playlist by id: %w", err)
	}
	return &p, nil
}

func (r *PlaylistRepository) GetByUsername(ctx context.Context, username string) ([]Playlist, error) {
	query := `
		SELECT id, username, name, comment, is_public, file_count, duration_seconds,
		       created_at, changed_at, imported_from
		FROM playlists WHERE username = $1
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query, username)
	if err != nil {
		return nil, fmt.Errorf("get playlists by username: %w", err)
	}
	defer rows.Close()

	var playlists []Playlist
	for rows.Next() {
		var p Playlist
		if err := rows.Scan(
			&p.ID, &p.Username, &p.Name, &p.Comment, &p.IsPublic, &p.FileCount, &p.DurationSeconds,
			&p.CreatedAt, &p.ChangedAt, &p.ImportedFrom,
		); err != nil {
			return nil, fmt.Errorf("scan playlist: %w", err)
		}
		playlists = append(playlists, p)
	}
	return playlists, rows.Err()
}

func (r *PlaylistRepository) GetPublic(ctx context.Context) ([]Playlist, error) {
	query := `
		SELECT id, username, name, comment, is_public, file_count, duration_seconds,
		       created_at, changed_at, imported_from
		FROM playlists WHERE is_public = true
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get public playlists: %w", err)
	}
	defer rows.Close()

	var playlists []Playlist
	for rows.Next() {
		var p Playlist
		if err := rows.Scan(
			&p.ID, &p.Username, &p.Name, &p.Comment, &p.IsPublic, &p.FileCount, &p.DurationSeconds,
			&p.CreatedAt, &p.ChangedAt, &p.ImportedFrom,
		); err != nil {
			return nil, fmt.Errorf("scan playlist: %w", err)
		}
		playlists = append(playlists, p)
	}
	return playlists, rows.Err()
}

func (r *PlaylistRepository) GetAll(ctx context.Context) ([]Playlist, error) {
	query := `
		SELECT id, username, name, comment, is_public, file_count, duration_seconds,
		       created_at, changed_at, imported_from
		FROM playlists ORDER BY name
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get all playlists: %w", err)
	}
	defer rows.Close()

	var playlists []Playlist
	for rows.Next() {
		var p Playlist
		if err := rows.Scan(
			&p.ID, &p.Username, &p.Name, &p.Comment, &p.IsPublic, &p.FileCount, &p.DurationSeconds,
			&p.CreatedAt, &p.ChangedAt, &p.ImportedFrom,
		); err != nil {
			return nil, fmt.Errorf("scan playlist: %w", err)
		}
		playlists = append(playlists, p)
	}
	return playlists, rows.Err()
}

func (r *PlaylistRepository) GetAccessible(ctx context.Context, username string) ([]Playlist, error) {
	query := `
		SELECT id, username, name, comment, is_public, file_count, duration_seconds,
		       created_at, changed_at, imported_from
		FROM playlists 
		WHERE username = $1 OR is_public = true
		ORDER BY name
	`
	rows, err := r.db.Query(ctx, query, username)
	if err != nil {
		return nil, fmt.Errorf("get accessible playlists: %w", err)
	}
	defer rows.Close()

	var playlists []Playlist
	for rows.Next() {
		var p Playlist
		if err := rows.Scan(
			&p.ID, &p.Username, &p.Name, &p.Comment, &p.IsPublic, &p.FileCount, &p.DurationSeconds,
			&p.CreatedAt, &p.ChangedAt, &p.ImportedFrom,
		); err != nil {
			return nil, fmt.Errorf("scan playlist: %w", err)
		}
		playlists = append(playlists, p)
	}
	return playlists, rows.Err()
}

func (r *PlaylistRepository) Create(ctx context.Context, p *Playlist) (int64, error) {
	query := `
		INSERT INTO playlists (username, name, comment, is_public, file_count, duration_seconds, imported_from)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, query,
		p.Username, p.Name, p.Comment, p.IsPublic, p.FileCount, p.DurationSeconds, p.ImportedFrom,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create playlist: %w", err)
	}
	return id, nil
}

func (r *PlaylistRepository) Update(ctx context.Context, p *Playlist) error {
	query := `
		UPDATE playlists 
		SET name = $2, comment = $3, is_public = $4, file_count = $5, duration_seconds = $6, changed_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		p.ID, p.Name, p.Comment, p.IsPublic, p.FileCount, p.DurationSeconds,
	)
	if err != nil {
		return fmt.Errorf("update playlist: %w", err)
	}
	return nil
}

func (r *PlaylistRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `DELETE FROM playlists WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete playlist: %w", err)
	}
	return nil
}

func (r *PlaylistRepository) GetFiles(ctx context.Context, playlistID int64) ([]PlaylistFile, error) {
	query := `
		SELECT id, playlist_id, media_file_id, position
		FROM playlist_files
		WHERE playlist_id = $1
		ORDER BY position
	`
	rows, err := r.db.Query(ctx, query, playlistID)
	if err != nil {
		return nil, fmt.Errorf("get playlist files: %w", err)
	}
	defer rows.Close()

	var files []PlaylistFile
	for rows.Next() {
		var pf PlaylistFile
		if err := rows.Scan(&pf.ID, &pf.PlaylistID, &pf.MediaFileID, &pf.Position); err != nil {
			return nil, fmt.Errorf("scan playlist file: %w", err)
		}
		files = append(files, pf)
	}
	return files, rows.Err()
}

func (r *PlaylistRepository) AddFile(ctx context.Context, playlistID, mediaFileID, position int) error {
	query := `
		INSERT INTO playlist_files (playlist_id, media_file_id, position)
		VALUES ($1, $2, $3)
	`
	_, err := r.db.Exec(ctx, query, playlistID, mediaFileID, position)
	if err != nil {
		return fmt.Errorf("add playlist file: %w", err)
	}
	return nil
}

func (r *PlaylistRepository) RemoveFile(ctx context.Context, playlistID, mediaFileID int64) error {
	query := `DELETE FROM playlist_files WHERE playlist_id = $1 AND media_file_id = $2`
	_, err := r.db.Exec(ctx, query, playlistID, mediaFileID)
	if err != nil {
		return fmt.Errorf("remove playlist file: %w", err)
	}
	return nil
}

func (r *PlaylistRepository) ClearFiles(ctx context.Context, playlistID int64) error {
	query := `DELETE FROM playlist_files WHERE playlist_id = $1`
	_, err := r.db.Exec(ctx, query, playlistID)
	if err != nil {
		return fmt.Errorf("clear playlist files: %w", err)
	}
	return nil
}

func (r *PlaylistRepository) SetFiles(ctx context.Context, playlistID int64, mediaFileIDs []int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM playlist_files WHERE playlist_id = $1`, playlistID); err != nil {
		return fmt.Errorf("clear existing files: %w", err)
	}

	for i, mediaFileID := range mediaFileIDs {
		if _, err := tx.Exec(ctx,
			`INSERT INTO playlist_files (playlist_id, media_file_id, position) VALUES ($1, $2, $3)`,
			playlistID, mediaFileID, i,
		); err != nil {
			return fmt.Errorf("insert playlist file at position %d: %w", i, err)
		}
	}

	var fileCount int
	var durationSeconds int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(mf.duration_seconds), 0)
		FROM media_files mf
		WHERE mf.id = ANY($1)
	`, mediaFileIDs).Scan(&fileCount, &durationSeconds); err != nil {
		return fmt.Errorf("calculate playlist stats: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE playlists SET file_count = $2, duration_seconds = $3, changed_at = NOW() WHERE id = $1`,
		playlistID, fileCount, durationSeconds,
	); err != nil {
		return fmt.Errorf("update playlist stats: %w", err)
	}

	return tx.Commit(ctx)
}
