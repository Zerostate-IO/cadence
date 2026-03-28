// Package authz provides authorization utilities for the Subsonic API.
package authz

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotAuthenticated = errors.New("not authenticated")
	ErrNotAuthorized    = errors.New("not authorized")
	ErrNotAdmin         = errors.New("user is not an admin")
	ErrNoOwnership      = errors.New("user does not own this resource")
	ErrResourceNotFound = errors.New("resource not found")
)

type User struct {
	ID             int64
	Username       string
	IsAdminRole    bool
	IsSettingsRole bool
	IsStreamRole   bool
	IsDownloadRole bool
	IsUploadRole   bool
	IsShareRole    bool
	IsJukeboxRole  bool
	IsPodcastRole  bool
	IsCoverArtRole bool
	IsCommentRole  bool
}

type Authorizer struct {
	db *pgxpool.Pool
}

func NewAuthorizer(db *pgxpool.Pool) *Authorizer {
	return &Authorizer{db: db}
}

func (a *Authorizer) GetUser(ctx context.Context, username string) (*User, error) {
	var user User
	err := a.db.QueryRow(ctx, `SELECT id, username FROM users WHERE username = $1`, username).Scan(&user.ID, &user.Username)
	if err != nil {
		return nil, err
	}

	roles, err := a.getRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	for _, role := range roles {
		switch role {
		case "admin":
			user.IsAdminRole = true
		case "settings":
			user.IsSettingsRole = true
		case "stream":
			user.IsStreamRole = true
		case "download":
			user.IsDownloadRole = true
		case "upload":
			user.IsUploadRole = true
		case "share":
			user.IsShareRole = true
		case "jukebox":
			user.IsJukeboxRole = true
		case "podcast":
			user.IsPodcastRole = true
		case "cover_art":
			user.IsCoverArtRole = true
		case "comment":
			user.IsCommentRole = true
		}
	}

	return &user, nil
}

func (a *Authorizer) getRoles(ctx context.Context, userID int64) ([]string, error) {
	rows, err := a.db.Query(ctx, `SELECT role FROM user_roles WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (a *Authorizer) IsAdmin(ctx context.Context, username string) (bool, error) {
	user, err := a.GetUser(ctx, username)
	if err != nil {
		return false, err
	}
	return user.IsAdminRole, nil
}

func (a *Authorizer) CheckPlaylistOwnership(ctx context.Context, playlistID int64, username string) error {
	isAdmin, err := a.IsAdmin(ctx, username)
	if err != nil {
		return err
	}
	if isAdmin {
		return nil
	}

	var owner string
	err = a.db.QueryRow(ctx, `SELECT username FROM playlists WHERE id = $1`, playlistID).Scan(&owner)
	if err != nil {
		return ErrResourceNotFound
	}
	if owner != username {
		return ErrNoOwnership
	}
	return nil
}

func (a *Authorizer) CheckPlaylistReadAccess(ctx context.Context, playlistID int64, username string) error {
	isAdmin, err := a.IsAdmin(ctx, username)
	if err != nil {
		return err
	}
	if isAdmin {
		return nil
	}

	var owner string
	var isPublic bool
	err = a.db.QueryRow(ctx, `SELECT username, is_public FROM playlists WHERE id = $1`, playlistID).Scan(&owner, &isPublic)
	if err != nil {
		return ErrResourceNotFound
	}

	if owner == username {
		return nil
	}

	if isPublic {
		return nil
	}

	return ErrNoOwnership
}

func (a *Authorizer) CheckPlaylistWriteAccess(ctx context.Context, playlistID int64, username string) error {
	return a.CheckPlaylistOwnership(ctx, playlistID, username)
}

func (a *Authorizer) CheckShareOwnership(ctx context.Context, shareID int64, username string) error {
	isAdmin, err := a.IsAdmin(ctx, username)
	if err != nil {
		return err
	}
	if isAdmin {
		return nil
	}

	var owner string
	err = a.db.QueryRow(ctx, `SELECT username FROM shares WHERE id = $1`, shareID).Scan(&owner)
	if err != nil {
		return ErrResourceNotFound
	}
	if owner != username {
		return ErrNoOwnership
	}
	return nil
}

func (a *Authorizer) CanCreateShare(ctx context.Context, username string) (bool, error) {
	user, err := a.GetUser(ctx, username)
	if err != nil {
		return false, err
	}
	return user.IsShareRole || user.IsAdminRole, nil
}

func (a *Authorizer) CheckBookmarkOwnership(ctx context.Context, username string) error {
	return nil
}

func (a *Authorizer) CheckPlayQueueOwnership(ctx context.Context, username string) error {
	return nil
}

func (a *Authorizer) CanViewOtherUsers(ctx context.Context, username string) (bool, error) {
	return a.IsAdmin(ctx, username)
}

func (a *Authorizer) CanModifyOtherUsers(ctx context.Context, username string) (bool, error) {
	return a.IsAdmin(ctx, username)
}

func (a *Authorizer) CanChangePassword(ctx context.Context, targetUsername, authUsername string) (bool, error) {
	user, err := a.GetUser(ctx, authUsername)
	if err != nil {
		return false, err
	}

	if user.IsAdminRole {
		return true, nil
	}

	if targetUsername == authUsername && user.IsSettingsRole {
		return true, nil
	}

	return false, nil
}

func (a *Authorizer) IsFolderAccessAllowed(ctx context.Context, folderID int64, username string) (bool, error) {
	var count int
	err := a.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM media_folder_users mfu
		WHERE mfu.username = $1 AND mfu.media_folder_id = $2`,
		username, folderID,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (a *Authorizer) GetMediaFoldersForUser(ctx context.Context, username string) ([]int64, error) {
	rows, err := a.db.Query(ctx, `
		SELECT mf.id FROM media_folders mf
		JOIN media_folder_users mfu ON mf.id = mfu.media_folder_id
		WHERE mfu.username = $1`,
		username,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folderIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		folderIDs = append(folderIDs, id)
	}
	return folderIDs, nil
}
