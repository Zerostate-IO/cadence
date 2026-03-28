// Package librarysocial implements the library social API endpoints.
// These endpoints provide playlists, shares, bookmarks, play queue, and rating functionality.
package librarysocial

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/legend/subsonic-go/internal/auth"
	"github.com/legend/subsonic-go/internal/authz"
	"github.com/legend/subsonic-go/internal/coreapi/response"
	"github.com/legend/subsonic-go/internal/ids"
	"github.com/legend/subsonic-go/internal/repo"
)

type PlaylistRepo interface {
	GetByID(ctx context.Context, id int64) (*repo.Playlist, error)
	GetByUsername(ctx context.Context, username string) ([]repo.Playlist, error)
	GetAccessible(ctx context.Context, username string) ([]repo.Playlist, error)
	GetAll(ctx context.Context) ([]repo.Playlist, error)
	Create(ctx context.Context, p *repo.Playlist) (int64, error)
	Update(ctx context.Context, p *repo.Playlist) error
	Delete(ctx context.Context, id int64) error
	GetFiles(ctx context.Context, playlistID int64) ([]repo.PlaylistFile, error)
	SetFiles(ctx context.Context, playlistID int64, mediaFileIDs []int64) error
}

type ShareRepo interface {
	GetByID(ctx context.Context, id int64) (*repo.Share, error)
	GetByName(ctx context.Context, name string) (*repo.Share, error)
	GetByUsername(ctx context.Context, username string) ([]repo.Share, error)
	GetAll(ctx context.Context) ([]repo.Share, error)
	Create(ctx context.Context, s *repo.Share) (int64, error)
	Update(ctx context.Context, s *repo.Share) error
	Delete(ctx context.Context, id int64) error
	GetFiles(ctx context.Context, shareID int64) ([]repo.ShareFile, error)
	SetFiles(ctx context.Context, shareID int64, paths []string) error
}

type BookmarkRepo interface {
	GetByUsername(ctx context.Context, username string) ([]repo.Bookmark, error)
	GetByMediaFile(ctx context.Context, username string, mediaFileID int64) (*repo.Bookmark, error)
	Upsert(ctx context.Context, b *repo.Bookmark) (int64, error)
	Delete(ctx context.Context, username string, mediaFileID int64) error
}

type PlayQueueRepo interface {
	GetByUsername(ctx context.Context, username string) (*repo.PlayQueue, []repo.PlayQueueItem, error)
	Save(ctx context.Context, pq *repo.PlayQueue, mediaFileIDs []int64) error
}

type RatingRepo interface {
	StarMediaFile(ctx context.Context, username string, mediaFileID int64) error
	UnstarMediaFile(ctx context.Context, username string, mediaFileID int64) error
	StarArtist(ctx context.Context, username string, artistID int64) error
	UnstarArtist(ctx context.Context, username string, artistID int64) error
	StarAlbum(ctx context.Context, username string, albumID int64) error
	UnstarAlbum(ctx context.Context, username string, albumID int64) error
	GetStarredMediaFiles(ctx context.Context, username string) ([]int64, error)
	GetStarredArtists(ctx context.Context, username string) ([]int64, error)
	GetStarredAlbums(ctx context.Context, username string) ([]int64, error)
}

type MediaFileRepo interface {
	GetByID(ctx context.Context, id int64) (*repo.MediaFile, error)
	GetByPath(ctx context.Context, path string) (*repo.MediaFile, error)
}

type ArtistRepo interface {
	GetByID(ctx context.Context, id int64) (*repo.Artist, error)
}

type AlbumRepo interface {
	GetByID(ctx context.Context, id int64) (*repo.Album, error)
}

type Authorizer interface {
	IsAdmin(ctx context.Context, username string) (bool, error)
	CheckPlaylistOwnership(ctx context.Context, playlistID int64, username string) error
	CheckPlaylistReadAccess(ctx context.Context, playlistID int64, username string) error
	CheckPlaylistWriteAccess(ctx context.Context, playlistID int64, username string) error
	CheckShareOwnership(ctx context.Context, shareID int64, username string) error
	CanCreateShare(ctx context.Context, username string) (bool, error)
}

type Handler struct {
	playlistRepo  PlaylistRepo
	shareRepo     ShareRepo
	bookmarkRepo  BookmarkRepo
	playQueueRepo PlayQueueRepo
	ratingRepo    RatingRepo
	mediaFileRepo MediaFileRepo
	artistRepo    ArtistRepo
	albumRepo     AlbumRepo
	authz         Authorizer
	idTranslator  *ids.Translator
}

func NewHandler(
	playlistRepo *repo.PlaylistRepository,
	shareRepo *repo.ShareRepository,
	bookmarkRepo *repo.BookmarkRepository,
	playQueueRepo *repo.PlayQueueRepository,
	ratingRepo *repo.RatingRepository,
	mediaFileRepo *repo.MediaFileRepository,
	artistRepo *repo.ArtistRepository,
	albumRepo *repo.AlbumRepository,
	authz *authz.Authorizer,
	idTranslator *ids.Translator,
) *Handler {
	return &Handler{
		playlistRepo:  playlistRepo,
		shareRepo:     shareRepo,
		bookmarkRepo:  bookmarkRepo,
		playQueueRepo: playQueueRepo,
		ratingRepo:    ratingRepo,
		mediaFileRepo: mediaFileRepo,
		artistRepo:    artistRepo,
		albumRepo:     albumRepo,
		authz:         authz,
		idTranslator:  idTranslator,
	}
}

func (h *Handler) GetPlaylists(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)

	var playlists []repo.Playlist
	var err error

	if username != "" {
		playlists, err = h.playlistRepo.GetAccessible(ctx, username)
	} else {
		playlists, err = h.playlistRepo.GetAll(ctx)
	}

	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get playlists: %w", err))
		return
	}

	resp := response.PlaylistsResponse{
		BaseResponse: response.NewSuccessResponse(),
		Playlists:    &response.Playlists{},
	}

	for _, p := range playlists {
		resp.Playlists.Playlists = append(resp.Playlists.Playlists, response.Playlist{
			ID:        h.idTranslator.ToExternal(p.ID),
			Name:      p.Name,
			Owner:     p.Username,
			Comment:   p.Comment,
			SongCount: p.FileCount,
			Created:   p.CreatedAt.Format(time.RFC3339),
			Changed:   p.ChangedAt.Format(time.RFC3339),
			Duration:  p.DurationSeconds,
			Public:    p.IsPublic,
		})
	}

	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) GetPlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)

	id := r.URL.Query().Get("id")
	if id == "" {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	translated, err := h.idTranslator.Translate(id)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id: %w", err))
		return
	}

	playlistID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	if err := h.authz.CheckPlaylistReadAccess(ctx, playlistID, username); err != nil {
		auth.WriteError(w, r, fmt.Errorf("access denied: %w", err))
		return
	}

	playlist, err := h.playlistRepo.GetByID(ctx, playlistID)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get playlist: %w", err))
		return
	}
	if playlist == nil {
		auth.WriteError(w, r, fmt.Errorf("playlist not found"))
		return
	}

	files, err := h.playlistRepo.GetFiles(ctx, playlistID)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get playlist files: %w", err))
		return
	}

	resp := response.PlaylistResponse{
		BaseResponse: response.NewSuccessResponse(),
		Playlist: &response.PlaylistWithSongs{
			Playlist: response.Playlist{
				ID:        h.idTranslator.ToExternal(playlist.ID),
				Name:      playlist.Name,
				Owner:     playlist.Username,
				Comment:   playlist.Comment,
				SongCount: playlist.FileCount,
				Created:   playlist.CreatedAt.Format(time.RFC3339),
				Changed:   playlist.ChangedAt.Format(time.RFC3339),
				Duration:  playlist.DurationSeconds,
				Public:    playlist.IsPublic,
			},
		},
	}

	for _, f := range files {
		mf, err := h.mediaFileRepo.GetByID(ctx, f.MediaFileID)
		if err != nil || mf == nil {
			continue
		}
		resp.Playlist.Entries = append(resp.Playlist.Entries, h.mediaFileToChild(*mf))
	}

	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) CreatePlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	name := r.URL.Query().Get("name")
	if name == "" {
		auth.WriteError(w, r, fmt.Errorf("missing name parameter"))
		return
	}

	playlist := &repo.Playlist{
		Username: username,
		Name:     name,
		Comment:  r.URL.Query().Get("comment"),
		IsPublic: r.URL.Query().Get("public") == "true",
	}

	id, err := h.playlistRepo.Create(ctx, playlist)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to create playlist: %w", err))
		return
	}

	songIDs := r.URL.Query()["songId"]
	if len(songIDs) > 0 {
		var mediaFileIDs []int64
		for _, songID := range songIDs {
			translated, err := h.idTranslator.Translate(songID)
			if err != nil {
				continue
			}
			if mfID, err := strconv.ParseInt(translated, 10, 64); err == nil {
				mediaFileIDs = append(mediaFileIDs, mfID)
			}
		}
		if len(mediaFileIDs) > 0 {
			_ = h.playlistRepo.SetFiles(ctx, id, mediaFileIDs)
		}
	}

	r.URL.Query().Set("id", h.idTranslator.ToExternal(id))
	h.GetPlaylist(w, r)
}

func (h *Handler) UpdatePlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)

	id := r.URL.Query().Get("id")
	if id == "" {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	translated, err := h.idTranslator.Translate(id)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id: %w", err))
		return
	}

	playlistID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	if err := h.authz.CheckPlaylistWriteAccess(ctx, playlistID, username); err != nil {
		auth.WriteError(w, r, fmt.Errorf("access denied: %w", err))
		return
	}

	playlist, err := h.playlistRepo.GetByID(ctx, playlistID)
	if err != nil || playlist == nil {
		auth.WriteError(w, r, fmt.Errorf("playlist not found"))
		return
	}

	if name := r.URL.Query().Get("name"); name != "" {
		playlist.Name = name
	}
	if comment := r.URL.Query().Get("comment"); comment != "" {
		playlist.Comment = comment
	}
	if public := r.URL.Query().Get("public"); public != "" {
		playlist.IsPublic = public == "true"
	}

	if err := h.playlistRepo.Update(ctx, playlist); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to update playlist: %w", err))
		return
	}

	songIDsToAdd := r.URL.Query()["songIdToAdd"]
	songIndicesToRemove := r.URL.Query()["songIndexToRemove"]

	if len(songIDsToAdd) > 0 || len(songIndicesToRemove) > 0 {
		files, err := h.playlistRepo.GetFiles(ctx, playlistID)
		if err != nil {
			auth.WriteError(w, r, fmt.Errorf("failed to get playlist files: %w", err))
			return
		}

		existingIDs := make([]int64, len(files))
		for i, f := range files {
			existingIDs[i] = f.MediaFileID
		}

		removeIndices := make(map[int]bool)
		for _, idx := range songIndicesToRemove {
			if i, err := strconv.Atoi(idx); err == nil && i >= 0 && i < len(existingIDs) {
				removeIndices[i] = true
			}
		}

		var newIDs []int64
		for i, id := range existingIDs {
			if !removeIndices[i] {
				newIDs = append(newIDs, id)
			}
		}

		for _, songID := range songIDsToAdd {
			translated, err := h.idTranslator.Translate(songID)
			if err != nil {
				continue
			}
			if mfID, err := strconv.ParseInt(translated, 10, 64); err == nil {
				newIDs = append(newIDs, mfID)
			}
		}

		if err := h.playlistRepo.SetFiles(ctx, playlistID, newIDs); err != nil {
			auth.WriteError(w, r, fmt.Errorf("failed to update playlist files: %w", err))
			return
		}
	}

	h.GetPlaylist(w, r)
}

func (h *Handler) DeletePlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)

	id := r.URL.Query().Get("id")
	if id == "" {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	translated, err := h.idTranslator.Translate(id)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id: %w", err))
		return
	}

	playlistID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	if err := h.authz.CheckPlaylistOwnership(ctx, playlistID, username); err != nil {
		auth.WriteError(w, r, fmt.Errorf("access denied: %w", err))
		return
	}

	if err := h.playlistRepo.Delete(ctx, playlistID); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to delete playlist: %w", err))
		return
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) GetBookmarks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	bookmarks, err := h.bookmarkRepo.GetByUsername(ctx, username)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get bookmarks: %w", err))
		return
	}

	resp := response.BookmarksResponse{
		BaseResponse: response.NewSuccessResponse(),
		Bookmarks:    &response.Bookmarks{},
	}

	for _, b := range bookmarks {
		mf, err := h.mediaFileRepo.GetByID(ctx, b.MediaFileID)
		if err != nil || mf == nil {
			continue
		}

		entry := h.mediaFileToChild(*mf)
		resp.Bookmarks.Bookmarks = append(resp.Bookmarks.Bookmarks, response.Bookmark{
			Position: b.PositionMillis,
			Username: b.Username,
			Comment:  b.Comment,
			Created:  b.CreatedAt.Format(time.RFC3339),
			Changed:  b.ChangedAt.Format(time.RFC3339),
			Entry:    &entry,
		})
	}

	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) CreateBookmark(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	position := r.URL.Query().Get("position")
	if position == "" {
		auth.WriteError(w, r, fmt.Errorf("missing position parameter"))
		return
	}

	translated, err := h.idTranslator.Translate(id)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id: %w", err))
		return
	}

	mediaFileID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	positionMillis, err := strconv.ParseInt(position, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid position format: %w", err))
		return
	}

	bookmark := &repo.Bookmark{
		MediaFileID:    mediaFileID,
		Username:       username,
		PositionMillis: positionMillis,
		Comment:        r.URL.Query().Get("comment"),
	}

	if _, err := h.bookmarkRepo.Upsert(ctx, bookmark); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to create bookmark: %w", err))
		return
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) DeleteBookmark(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	translated, err := h.idTranslator.Translate(id)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id: %w", err))
		return
	}

	mediaFileID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	if err := h.bookmarkRepo.Delete(ctx, username, mediaFileID); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to delete bookmark: %w", err))
		return
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) GetPlayQueue(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	pq, items, err := h.playQueueRepo.GetByUsername(ctx, username)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get play queue: %w", err))
		return
	}

	if pq == nil {
		resp := response.PlayQueueResponse{
			BaseResponse: response.NewSuccessResponse(),
		}
		auth.WriteXMLResponse(w, r, resp)
		return
	}

	resp := response.PlayQueueResponse{
		BaseResponse: response.NewSuccessResponse(),
		PlayQueue: &response.PlayQueue{
			Username:  pq.Username,
			Current:   h.idTranslator.ToExternal(pq.CurrentMediaID),
			Position:  pq.PositionMillis,
			Changed:   pq.ChangedAt.Format(time.RFC3339),
			ChangedBy: pq.ChangedBy,
		},
	}

	for _, item := range items {
		mf, err := h.mediaFileRepo.GetByID(ctx, item.MediaFileID)
		if err != nil || mf == nil {
			continue
		}
		resp.PlayQueue.Entries = append(resp.PlayQueue.Entries, h.mediaFileToChild(*mf))
	}

	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) SavePlayQueue(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	songIDs := r.URL.Query()["id"]
	current := r.URL.Query().Get("current")
	position := r.URL.Query().Get("position")

	var mediaFileIDs []int64
	for _, songID := range songIDs {
		translated, err := h.idTranslator.Translate(songID)
		if err != nil {
			continue
		}
		if mfID, err := strconv.ParseInt(translated, 10, 64); err == nil {
			mediaFileIDs = append(mediaFileIDs, mfID)
		}
	}

	var currentMediaID int64
	if current != "" {
		translated, err := h.idTranslator.Translate(current)
		if err == nil {
			currentMediaID, _ = strconv.ParseInt(translated, 10, 64)
		}
	}

	var positionMillis int64
	if position != "" {
		positionMillis, _ = strconv.ParseInt(position, 10, 64)
	}

	pq := &repo.PlayQueue{
		Username:       username,
		CurrentMediaID: currentMediaID,
		PositionMillis: positionMillis,
		ChangedBy:      r.URL.Query().Get("c"),
	}

	if err := h.playQueueRepo.Save(ctx, pq, mediaFileIDs); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to save play queue: %w", err))
		return
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) GetShares(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)

	var shares []repo.Share
	var err error

	if username != "" {
		shares, err = h.shareRepo.GetByUsername(ctx, username)
	} else {
		shares, err = h.shareRepo.GetAll(ctx)
	}

	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get shares: %w", err))
		return
	}

	resp := response.SharesResponse{
		BaseResponse: response.NewSuccessResponse(),
		Shares:       &response.Shares{},
	}

	for _, s := range shares {
		share := response.Share{
			ID:          h.idTranslator.ToExternal(s.ID),
			URL:         fmt.Sprintf("/share/%s", s.Name),
			Username:    s.Username,
			Created:     s.CreatedAt.Format(time.RFC3339),
			VisitCount:  s.VisitCount,
			Description: s.Description,
		}
		if s.ExpiresAt != nil {
			share.Expires = s.ExpiresAt.Format(time.RFC3339)
		}
		if s.LastVisitedAt != nil {
			share.LastVisited = s.LastVisitedAt.Format(time.RFC3339)
		}
		resp.Shares.Shares = append(resp.Shares.Shares, share)
	}

	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) CreateShare(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	canShare, err := h.authz.CanCreateShare(ctx, username)
	if err != nil || !canShare {
		auth.WriteError(w, r, fmt.Errorf("share role required"))
		return
	}

	songIDs := r.URL.Query()["id"]
	if len(songIDs) == 0 {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	share := &repo.Share{
		Username:    username,
		Description: r.URL.Query().Get("description"),
	}

	if expires := r.URL.Query().Get("expires"); expires != "" {
		if days, err := strconv.Atoi(expires); err == nil && days > 0 {
			exp := time.Now().AddDate(0, 0, days)
			share.ExpiresAt = &exp
		}
	}

	id, err := h.shareRepo.Create(ctx, share)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to create share: %w", err))
		return
	}

	var paths []string
	for _, songID := range songIDs {
		translated, err := h.idTranslator.Translate(songID)
		if err != nil {
			continue
		}
		if mfID, err := strconv.ParseInt(translated, 10, 64); err == nil {
			mf, err := h.mediaFileRepo.GetByID(ctx, mfID)
			if err == nil && mf != nil {
				paths = append(paths, mf.Path)
			}
		}
	}

	if len(paths) > 0 {
		_ = h.shareRepo.SetFiles(ctx, id, paths)
	}

	h.GetShares(w, r)
}

func (h *Handler) UpdateShare(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)

	id := r.URL.Query().Get("id")
	if id == "" {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	translated, err := h.idTranslator.Translate(id)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id: %w", err))
		return
	}

	shareID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	if err := h.authz.CheckShareOwnership(ctx, shareID, username); err != nil {
		auth.WriteError(w, r, fmt.Errorf("access denied: %w", err))
		return
	}

	share, err := h.shareRepo.GetByID(ctx, shareID)
	if err != nil || share == nil {
		auth.WriteError(w, r, fmt.Errorf("share not found"))
		return
	}

	if desc := r.URL.Query().Get("description"); desc != "" {
		share.Description = desc
	}
	if expires := r.URL.Query().Get("expires"); expires != "" {
		if days, err := strconv.Atoi(expires); err == nil && days > 0 {
			exp := time.Now().AddDate(0, 0, days)
			share.ExpiresAt = &exp
		}
	}

	if err := h.shareRepo.Update(ctx, share); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to update share: %w", err))
		return
	}

	h.GetShares(w, r)
}

func (h *Handler) DeleteShare(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)

	id := r.URL.Query().Get("id")
	if id == "" {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	translated, err := h.idTranslator.Translate(id)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id: %w", err))
		return
	}

	shareID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	if err := h.authz.CheckShareOwnership(ctx, shareID, username); err != nil {
		auth.WriteError(w, r, fmt.Errorf("access denied: %w", err))
		return
	}

	if err := h.shareRepo.Delete(ctx, shareID); err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to delete share: %w", err))
		return
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) Star(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	ids := r.URL.Query()["id"]
	albumIDs := r.URL.Query()["albumId"]
	artistIDs := r.URL.Query()["artistId"]

	for _, id := range ids {
		translated, err := h.idTranslator.Translate(id)
		if err != nil {
			continue
		}
		if mfID, err := strconv.ParseInt(translated, 10, 64); err == nil {
			_ = h.ratingRepo.StarMediaFile(ctx, username, mfID)
		}
	}

	for _, albumID := range albumIDs {
		translated, err := h.idTranslator.Translate(albumID)
		if err != nil {
			continue
		}
		if aID, err := strconv.ParseInt(translated, 10, 64); err == nil {
			_ = h.ratingRepo.StarAlbum(ctx, username, aID)
		}
	}

	for _, artistID := range artistIDs {
		translated, err := h.idTranslator.Translate(artistID)
		if err != nil {
			continue
		}
		if aID, err := strconv.ParseInt(translated, 10, 64); err == nil {
			_ = h.ratingRepo.StarArtist(ctx, username, aID)
		}
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) Unstar(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	ids := r.URL.Query()["id"]
	albumIDs := r.URL.Query()["albumId"]
	artistIDs := r.URL.Query()["artistId"]

	for _, id := range ids {
		translated, err := h.idTranslator.Translate(id)
		if err != nil {
			continue
		}
		if mfID, err := strconv.ParseInt(translated, 10, 64); err == nil {
			_ = h.ratingRepo.UnstarMediaFile(ctx, username, mfID)
		}
	}

	for _, albumID := range albumIDs {
		translated, err := h.idTranslator.Translate(albumID)
		if err != nil {
			continue
		}
		if aID, err := strconv.ParseInt(translated, 10, 64); err == nil {
			_ = h.ratingRepo.UnstarAlbum(ctx, username, aID)
		}
	}

	for _, artistID := range artistIDs {
		translated, err := h.idTranslator.Translate(artistID)
		if err != nil {
			continue
		}
		if aID, err := strconv.ParseInt(translated, 10, 64); err == nil {
			_ = h.ratingRepo.UnstarArtist(ctx, username, aID)
		}
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) GetStarred(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	mediaFileIDs, err := h.ratingRepo.GetStarredMediaFiles(ctx, username)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get starred: %w", err))
		return
	}

	resp := struct {
		response.BaseResponse
		Starred *response.SearchResult2 `xml:"starred"`
	}{
		BaseResponse: response.NewSuccessResponse(),
		Starred:      &response.SearchResult2{},
	}

	for _, mfID := range mediaFileIDs {
		mf, err := h.mediaFileRepo.GetByID(ctx, mfID)
		if err != nil || mf == nil {
			continue
		}
		resp.Starred.Children = append(resp.Starred.Children, h.mediaFileToChild(*mf))
	}

	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) GetStarred2(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	mediaFileIDs, _ := h.ratingRepo.GetStarredMediaFiles(ctx, username)
	artistIDs, _ := h.ratingRepo.GetStarredArtists(ctx, username)
	albumIDs, _ := h.ratingRepo.GetStarredAlbums(ctx, username)

	resp := struct {
		response.BaseResponse
		Starred2 *response.SearchResult3 `xml:"starred2"`
	}{
		BaseResponse: response.NewSuccessResponse(),
		Starred2:     &response.SearchResult3{},
	}

	for _, mfID := range mediaFileIDs {
		mf, err := h.mediaFileRepo.GetByID(ctx, mfID)
		if err != nil || mf == nil {
			continue
		}
		resp.Starred2.Songs = append(resp.Starred2.Songs, h.mediaFileToChild(*mf))
	}

	for _, aID := range artistIDs {
		artist, err := h.artistRepo.GetByID(ctx, aID)
		if err != nil || artist == nil {
			continue
		}
		resp.Starred2.Artists = append(resp.Starred2.Artists, response.ArtistID3{
			ID:         h.idTranslator.ToExternal(artist.ID),
			Name:       artist.Name,
			AlbumCount: artist.AlbumCount,
		})
	}

	for _, aID := range albumIDs {
		album, err := h.albumRepo.GetByID(ctx, aID)
		if err != nil || album == nil {
			continue
		}
		albumID3 := response.AlbumID3{
			ID:        h.idTranslator.ToExternal(album.ID),
			Name:      album.Name,
			Artist:    album.Artist,
			SongCount: album.SongCount,
			Duration:  album.Duration,
			Year:      album.Year,
			Genre:     album.Genre,
		}
		if album.CoverArtPath != "" {
			albumID3.CoverArt = ids.AlbumCoverArtPrefix + h.idTranslator.ToExternal(album.ID)
		}
		resp.Starred2.Albums = append(resp.Starred2.Albums, albumID3)
	}

	auth.WriteXMLResponse(w, r, resp)
}

func (h *Handler) SetRating(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)
	if username == "" {
		auth.WriteError(w, r, fmt.Errorf("authentication required"))
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	rating := r.URL.Query().Get("rating")
	if rating == "" {
		auth.WriteError(w, r, fmt.Errorf("missing rating parameter"))
		return
	}

	ratingVal, err := strconv.Atoi(rating)
	if err != nil || ratingVal < 0 || ratingVal > 5 {
		auth.WriteError(w, r, fmt.Errorf("invalid rating value"))
		return
	}

	translated, err := h.idTranslator.Translate(id)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id: %w", err))
		return
	}

	mfID, err := strconv.ParseInt(translated, 10, 64)
	if err == nil {
		if ratingVal == 0 {
			_ = h.ratingRepo.UnstarMediaFile(ctx, username, mfID)
		} else if ratingVal >= 4 {
			_ = h.ratingRepo.StarMediaFile(ctx, username, mfID)
		}
	}

	auth.WriteXMLResponse(w, r, response.NewSuccessResponse())
}

func (h *Handler) mediaFileToChild(mf repo.MediaFile) response.Child {
	child := response.Child{
		ID:          h.idTranslator.ToExternal(mf.ID),
		Title:       mf.Title,
		IsDir:       mf.MediaType == "directory",
		Album:       mf.Album,
		Artist:      mf.Artist,
		Track:       mf.TrackNumber,
		Year:        mf.Year,
		Genre:       mf.Genre,
		CoverArt:    h.idTranslator.ToExternal(mf.ID),
		Size:        mf.FileSize,
		ContentType: getContentType(mf.Format),
		Suffix:      mf.Format,
		Path:        mf.Path,
		Duration:    mf.Duration,
		BitRate:     mf.BitRate,
		DiscNumber:  mf.DiscNumber,
		IsVideo:     mf.MediaType == "video",
	}

	if mf.CoverArtPath != "" {
		child.CoverArt = h.idTranslator.ToExternal(mf.ID)
	}

	if !mf.CreatedAt.IsZero() {
		child.Created = mf.CreatedAt.Format(time.RFC3339)
	}

	child.Type = "music"
	if mf.MediaType == "video" {
		child.Type = "video"
	}

	return child
}

func getContentType(format string) string {
	switch strings.ToLower(format) {
	case "mp3":
		return "audio/mpeg"
	case "flac":
		return "audio/flac"
	case "ogg":
		return "audio/ogg"
	case "m4a", "aac":
		return "audio/mp4"
	case "wav":
		return "audio/wav"
	default:
		return "audio/mpeg"
	}
}
