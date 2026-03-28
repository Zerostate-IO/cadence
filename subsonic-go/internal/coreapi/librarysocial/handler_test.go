package librarysocial

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/legend/subsonic-go/internal/auth"
	"github.com/legend/subsonic-go/internal/ids"
	"github.com/legend/subsonic-go/internal/repo"
)

type mockPlaylistRepo struct {
	playlists []repo.Playlist
}

func (m *mockPlaylistRepo) GetByID(ctx context.Context, id int64) (*repo.Playlist, error) {
	for _, p := range m.playlists {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, nil
}

func (m *mockPlaylistRepo) GetByUsername(ctx context.Context, username string) ([]repo.Playlist, error) {
	var result []repo.Playlist
	for _, p := range m.playlists {
		if p.Username == username {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockPlaylistRepo) GetAccessible(ctx context.Context, username string) ([]repo.Playlist, error) {
	var result []repo.Playlist
	for _, p := range m.playlists {
		if p.Username == username || p.IsPublic {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockPlaylistRepo) GetAll(ctx context.Context) ([]repo.Playlist, error) {
	return m.playlists, nil
}

func (m *mockPlaylistRepo) Create(ctx context.Context, p *repo.Playlist) (int64, error) {
	p.ID = int64(len(m.playlists) + 1)
	m.playlists = append(m.playlists, *p)
	return p.ID, nil
}

func (m *mockPlaylistRepo) Update(ctx context.Context, p *repo.Playlist) error {
	for i, pl := range m.playlists {
		if pl.ID == p.ID {
			m.playlists[i] = *p
			return nil
		}
	}
	return nil
}

func (m *mockPlaylistRepo) Delete(ctx context.Context, id int64) error {
	for i, p := range m.playlists {
		if p.ID == id {
			m.playlists = append(m.playlists[:i], m.playlists[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *mockPlaylistRepo) GetFiles(ctx context.Context, playlistID int64) ([]repo.PlaylistFile, error) {
	return nil, nil
}

func (m *mockPlaylistRepo) SetFiles(ctx context.Context, playlistID int64, mediaFileIDs []int64) error {
	return nil
}

type mockShareRepo struct {
	shares []repo.Share
}

func (m *mockShareRepo) GetByID(ctx context.Context, id int64) (*repo.Share, error) {
	for _, s := range m.shares {
		if s.ID == id {
			return &s, nil
		}
	}
	return nil, nil
}

func (m *mockShareRepo) GetByName(ctx context.Context, name string) (*repo.Share, error) {
	for _, s := range m.shares {
		if s.Name == name {
			return &s, nil
		}
	}
	return nil, nil
}

func (m *mockShareRepo) GetByUsername(ctx context.Context, username string) ([]repo.Share, error) {
	var result []repo.Share
	for _, s := range m.shares {
		if s.Username == username {
			result = append(result, s)
		}
	}
	return result, nil
}

func (m *mockShareRepo) GetAll(ctx context.Context) ([]repo.Share, error) {
	return m.shares, nil
}

func (m *mockShareRepo) Create(ctx context.Context, s *repo.Share) (int64, error) {
	s.ID = int64(len(m.shares) + 1)
	m.shares = append(m.shares, *s)
	return s.ID, nil
}

func (m *mockShareRepo) Update(ctx context.Context, s *repo.Share) error {
	for i, sh := range m.shares {
		if sh.ID == s.ID {
			m.shares[i] = *s
			return nil
		}
	}
	return nil
}

func (m *mockShareRepo) Delete(ctx context.Context, id int64) error {
	for i, s := range m.shares {
		if s.ID == id {
			m.shares = append(m.shares[:i], m.shares[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *mockShareRepo) GetFiles(ctx context.Context, shareID int64) ([]repo.ShareFile, error) {
	return nil, nil
}

func (m *mockShareRepo) SetFiles(ctx context.Context, shareID int64, paths []string) error {
	return nil
}

type mockBookmarkRepo struct {
	bookmarks []repo.Bookmark
}

func (m *mockBookmarkRepo) GetByUsername(ctx context.Context, username string) ([]repo.Bookmark, error) {
	var result []repo.Bookmark
	for _, b := range m.bookmarks {
		if b.Username == username {
			result = append(result, b)
		}
	}
	return result, nil
}

func (m *mockBookmarkRepo) GetByMediaFile(ctx context.Context, username string, mediaFileID int64) (*repo.Bookmark, error) {
	for _, b := range m.bookmarks {
		if b.Username == username && b.MediaFileID == mediaFileID {
			return &b, nil
		}
	}
	return nil, nil
}

func (m *mockBookmarkRepo) Upsert(ctx context.Context, b *repo.Bookmark) (int64, error) {
	for i, bk := range m.bookmarks {
		if bk.Username == b.Username && bk.MediaFileID == b.MediaFileID {
			m.bookmarks[i] = *b
			return bk.ID, nil
		}
	}
	b.ID = int64(len(m.bookmarks) + 1)
	m.bookmarks = append(m.bookmarks, *b)
	return b.ID, nil
}

func (m *mockBookmarkRepo) Delete(ctx context.Context, username string, mediaFileID int64) error {
	for i, b := range m.bookmarks {
		if b.Username == username && b.MediaFileID == b.MediaFileID {
			m.bookmarks = append(m.bookmarks[:i], m.bookmarks[i+1:]...)
			return nil
		}
	}
	return nil
}

type mockPlayQueueRepo struct {
	playQueues []repo.PlayQueue
	items      []repo.PlayQueueItem
}

func (m *mockPlayQueueRepo) GetByUsername(ctx context.Context, username string) (*repo.PlayQueue, []repo.PlayQueueItem, error) {
	for _, pq := range m.playQueues {
		if pq.Username == username {
			return &pq, m.items, nil
		}
	}
	return nil, nil, nil
}

func (m *mockPlayQueueRepo) Save(ctx context.Context, pq *repo.PlayQueue, mediaFileIDs []int64) error {
	for i, q := range m.playQueues {
		if q.Username == pq.Username {
			m.playQueues[i] = *pq
			return nil
		}
	}
	m.playQueues = append(m.playQueues, *pq)
	return nil
}

type mockRatingRepo struct {
	stars          map[int64][]string
	starredArtists map[int64][]string
	starredAlbums  map[int64][]string
}

func newMockRatingRepo() *mockRatingRepo {
	return &mockRatingRepo{
		stars:          make(map[int64][]string),
		starredArtists: make(map[int64][]string),
		starredAlbums:  make(map[int64][]string),
	}
}

func (m *mockRatingRepo) StarMediaFile(ctx context.Context, username string, mediaFileID int64) error {
	if m.stars[mediaFileID] == nil {
		m.stars[mediaFileID] = []string{}
	}
	for _, u := range m.stars[mediaFileID] {
		if u == username {
			return nil
		}
	}
	m.stars[mediaFileID] = append(m.stars[mediaFileID], username)
	return nil
}

func (m *mockRatingRepo) UnstarMediaFile(ctx context.Context, username string, mediaFileID int64) error {
	users := m.stars[mediaFileID]
	for i, u := range users {
		if u == username {
			m.stars[mediaFileID] = append(users[:i], users[i+1:]...)
			break
		}
	}
	return nil
}

func (m *mockRatingRepo) StarArtist(ctx context.Context, username string, artistID int64) error {
	if m.starredArtists[artistID] == nil {
		m.starredArtists[artistID] = []string{}
	}
	for _, u := range m.starredArtists[artistID] {
		if u == username {
			return nil
		}
	}
	m.starredArtists[artistID] = append(m.starredArtists[artistID], username)
	return nil
}

func (m *mockRatingRepo) UnstarArtist(ctx context.Context, username string, artistID int64) error {
	users := m.starredArtists[artistID]
	for i, u := range users {
		if u == username {
			m.starredArtists[artistID] = append(users[:i], users[i+1:]...)
			break
		}
	}
	return nil
}

func (m *mockRatingRepo) StarAlbum(ctx context.Context, username string, albumID int64) error {
	if m.starredAlbums[albumID] == nil {
		m.starredAlbums[albumID] = []string{}
	}
	for _, u := range m.starredAlbums[albumID] {
		if u == username {
			return nil
		}
	}
	m.starredAlbums[albumID] = append(m.starredAlbums[albumID], username)
	return nil
}

func (m *mockRatingRepo) UnstarAlbum(ctx context.Context, username string, albumID int64) error {
	users := m.starredAlbums[albumID]
	for i, u := range users {
		if u == username {
			m.starredAlbums[albumID] = append(users[:i], users[i+1:]...)
			break
		}
	}
	return nil
}

func (m *mockRatingRepo) GetStarredMediaFiles(ctx context.Context, username string) ([]int64, error) {
	var result []int64
	for id, users := range m.stars {
		for _, u := range users {
			if u == username {
				result = append(result, id)
				break
			}
		}
	}
	return result, nil
}

func (m *mockRatingRepo) GetStarredArtists(ctx context.Context, username string) ([]int64, error) {
	var result []int64
	for id, users := range m.starredArtists {
		for _, u := range users {
			if u == username {
				result = append(result, id)
				break
			}
		}
	}
	return result, nil
}

func (m *mockRatingRepo) GetStarredAlbums(ctx context.Context, username string) ([]int64, error) {
	var result []int64
	for id, users := range m.starredAlbums {
		for _, u := range users {
			if u == username {
				result = append(result, id)
				break
			}
		}
	}
	return result, nil
}

type mockMediaFileRepo struct {
	files []repo.MediaFile
}

func (m *mockMediaFileRepo) GetByID(ctx context.Context, id int64) (*repo.MediaFile, error) {
	for _, f := range m.files {
		if f.ID == id {
			return &f, nil
		}
	}
	return nil, nil
}

func (m *mockMediaFileRepo) GetByPath(ctx context.Context, path string) (*repo.MediaFile, error) {
	for _, f := range m.files {
		if f.Path == path {
			return &f, nil
		}
	}
	return nil, nil
}

type mockArtistRepo struct {
	artists []repo.Artist
}

func (m *mockArtistRepo) GetByID(ctx context.Context, id int64) (*repo.Artist, error) {
	for _, a := range m.artists {
		if a.ID == id {
			return &a, nil
		}
	}
	return nil, nil
}

type mockAlbumRepo struct {
	albums []repo.Album
}

func (m *mockAlbumRepo) GetByID(ctx context.Context, id int64) (*repo.Album, error) {
	for _, a := range m.albums {
		if a.ID == id {
			return &a, nil
		}
	}
	return nil, nil
}

type mockAuthorizer struct{}

func (m *mockAuthorizer) IsAdmin(ctx context.Context, username string) (bool, error) {
	return false, nil
}

func (m *mockAuthorizer) CheckPlaylistOwnership(ctx context.Context, playlistID int64, username string) error {
	return nil
}

func (m *mockAuthorizer) CheckPlaylistReadAccess(ctx context.Context, playlistID int64, username string) error {
	return nil
}

func (m *mockAuthorizer) CheckPlaylistWriteAccess(ctx context.Context, playlistID int64, username string) error {
	return nil
}

func (m *mockAuthorizer) CheckShareOwnership(ctx context.Context, shareID int64, username string) error {
	return nil
}

func (m *mockAuthorizer) CanCreateShare(ctx context.Context, username string) (bool, error) {
	return true, nil
}

func mockPathLookup(path string) (int64, error) {
	return 0, nil
}

func newTestHandler(
	playlistRepo *mockPlaylistRepo,
	shareRepo *mockShareRepo,
	bookmarkRepo *mockBookmarkRepo,
	playQueueRepo *mockPlayQueueRepo,
	ratingRepo *mockRatingRepo,
	mediaFileRepo *mockMediaFileRepo,
	artistRepo *mockArtistRepo,
	albumRepo *mockAlbumRepo,
) *Handler {
	translator := ids.NewTranslator(mockPathLookup)
	return &Handler{
		playlistRepo:  playlistRepo,
		shareRepo:     shareRepo,
		bookmarkRepo:  bookmarkRepo,
		playQueueRepo: playQueueRepo,
		ratingRepo:    ratingRepo,
		mediaFileRepo: mediaFileRepo,
		artistRepo:    artistRepo,
		albumRepo:     albumRepo,
		authz:         &mockAuthorizer{},
		idTranslator:  translator,
	}
}

func TestGetPlaylists(t *testing.T) {
	playlistRepo := &mockPlaylistRepo{
		playlists: []repo.Playlist{
			{ID: 1, Username: "user1", Name: "My Playlist", IsPublic: false, CreatedAt: time.Now()},
			{ID: 2, Username: "user1", Name: "Public Playlist", IsPublic: true, CreatedAt: time.Now()},
		},
	}

	h := newTestHandler(playlistRepo, nil, nil, nil, nil, nil, nil, nil)

	req := httptest.NewRequest("GET", "/rest/getPlaylists?u=user1&p=pass&v=1.13.0&c=test", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetPlaylists(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok' in response, got: %s", body)
	}
}

func TestCreatePlaylist(t *testing.T) {
	playlistRepo := &mockPlaylistRepo{playlists: []repo.Playlist{}}

	h := newTestHandler(playlistRepo, nil, nil, nil, nil, nil, nil, nil)

	req := httptest.NewRequest("POST", "/rest/createPlaylist?u=user1&p=pass&v=1.13.0&c=test&name=NewPlaylist", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.CreatePlaylist(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	if len(playlistRepo.playlists) != 1 {
		t.Errorf("expected 1 playlist, got %d", len(playlistRepo.playlists))
	}
}

func TestDeletePlaylist(t *testing.T) {
	playlistRepo := &mockPlaylistRepo{
		playlists: []repo.Playlist{
			{ID: 1, Username: "user1", Name: "Test Playlist", CreatedAt: time.Now()},
		},
	}

	h := newTestHandler(playlistRepo, nil, nil, nil, nil, nil, nil, nil)

	req := httptest.NewRequest("POST", "/rest/deletePlaylist?u=user1&p=pass&v=1.13.0&c=test&id=1", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.DeletePlaylist(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	if len(playlistRepo.playlists) != 0 {
		t.Errorf("expected 0 playlists, got %d", len(playlistRepo.playlists))
	}
}

func TestGetBookmarks(t *testing.T) {
	bookmarkRepo := &mockBookmarkRepo{
		bookmarks: []repo.Bookmark{
			{ID: 1, Username: "user1", MediaFileID: 1, PositionMillis: 30000, CreatedAt: time.Now(), ChangedAt: time.Now()},
		},
	}
	mediaFileRepo := &mockMediaFileRepo{
		files: []repo.MediaFile{
			{ID: 1, Title: "Test Song", Path: "/music/test.mp3"},
		},
	}

	h := newTestHandler(nil, nil, bookmarkRepo, nil, nil, mediaFileRepo, nil, nil)

	req := httptest.NewRequest("GET", "/rest/getBookmarks?u=user1&p=pass&v=1.13.0&c=test", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetBookmarks(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok' in response, got: %s", body)
	}
}

func TestGetPlayQueue(t *testing.T) {
	playQueueRepo := &mockPlayQueueRepo{
		playQueues: []repo.PlayQueue{
			{ID: 1, Username: "user1", CurrentMediaID: 1, PositionMillis: 60000, ChangedAt: time.Now()},
		},
	}
	mediaFileRepo := &mockMediaFileRepo{
		files: []repo.MediaFile{
			{ID: 1, Title: "Test Song", Path: "/music/test.mp3"},
		},
	}

	h := newTestHandler(nil, nil, nil, playQueueRepo, nil, mediaFileRepo, nil, nil)

	req := httptest.NewRequest("GET", "/rest/getPlayQueue?u=user1&p=pass&v=1.13.0&c=test", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetPlayQueue(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok' in response, got: %s", body)
	}
}

func TestSavePlayQueue(t *testing.T) {
	playQueueRepo := &mockPlayQueueRepo{playQueues: []repo.PlayQueue{}}
	mediaFileRepo := &mockMediaFileRepo{
		files: []repo.MediaFile{
			{ID: 1, Title: "Test Song", Path: "/music/test.mp3"},
		},
	}

	h := newTestHandler(nil, nil, nil, playQueueRepo, nil, mediaFileRepo, nil, nil)

	req := httptest.NewRequest("POST", "/rest/savePlayQueue?u=user1&p=pass&v=1.13.0&c=test&id=1&current=1&position=30000", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.SavePlayQueue(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestStar(t *testing.T) {
	ratingRepo := newMockRatingRepo()
	mediaFileRepo := &mockMediaFileRepo{
		files: []repo.MediaFile{
			{ID: 1, Title: "Test Song", Path: "/music/test.mp3"},
		},
	}

	h := newTestHandler(nil, nil, nil, nil, ratingRepo, mediaFileRepo, nil, nil)

	req := httptest.NewRequest("POST", "/rest/star?u=user1&p=pass&v=1.13.0&c=test&id=1", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.Star(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	starred, _ := ratingRepo.GetStarredMediaFiles(context.Background(), "user1")
	if len(starred) != 1 || starred[0] != 1 {
		t.Errorf("expected media file 1 to be starred, got %v", starred)
	}
}

func TestUnstar(t *testing.T) {
	ratingRepo := newMockRatingRepo()
	ratingRepo.StarMediaFile(context.Background(), "user1", 1)
	mediaFileRepo := &mockMediaFileRepo{
		files: []repo.MediaFile{
			{ID: 1, Title: "Test Song", Path: "/music/test.mp3"},
		},
	}

	h := newTestHandler(nil, nil, nil, nil, ratingRepo, mediaFileRepo, nil, nil)

	req := httptest.NewRequest("POST", "/rest/unstar?u=user1&p=pass&v=1.13.0&c=test&id=1", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.Unstar(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	starred, _ := ratingRepo.GetStarredMediaFiles(context.Background(), "user1")
	if len(starred) != 0 {
		t.Error("expected media file to be unstarred")
	}
}

func TestGetStarred(t *testing.T) {
	ratingRepo := newMockRatingRepo()
	ratingRepo.StarMediaFile(context.Background(), "user1", 1)
	mediaFileRepo := &mockMediaFileRepo{
		files: []repo.MediaFile{
			{ID: 1, Title: "Starred Song", Path: "/music/starred.mp3"},
		},
	}

	h := newTestHandler(nil, nil, nil, nil, ratingRepo, mediaFileRepo, nil, nil)

	req := httptest.NewRequest("GET", "/rest/getStarred?u=user1&p=pass&v=1.13.0&c=test", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetStarred(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok' in response, got: %s", body)
	}
}

func TestGetContentType(t *testing.T) {
	tests := []struct {
		format   string
		expected string
	}{
		{"mp3", "audio/mpeg"},
		{"flac", "audio/flac"},
		{"ogg", "audio/ogg"},
		{"m4a", "audio/mp4"},
		{"aac", "audio/mp4"},
		{"wav", "audio/wav"},
		{"unknown", "audio/mpeg"},
		{"", "audio/mpeg"},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			got := getContentType(tt.format)
			if got != tt.expected {
				t.Errorf("getContentType(%q) = %q, want %q", tt.format, got, tt.expected)
			}
		})
	}
}

func TestUnauthenticatedRequest(t *testing.T) {
	playlistRepo := &mockPlaylistRepo{playlists: []repo.Playlist{}}
	h := newTestHandler(playlistRepo, nil, nil, nil, nil, nil, nil, nil)

	req := httptest.NewRequest("GET", "/rest/getPlaylists?p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetPlaylists(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok' for unauthenticated request, got: %s", body)
	}
}

func TestStarArtist(t *testing.T) {
	ratingRepo := newMockRatingRepo()
	artistRepo := &mockArtistRepo{
		artists: []repo.Artist{
			{ID: 1, Name: "Test Artist"},
		},
	}

	h := newTestHandler(nil, nil, nil, nil, ratingRepo, nil, artistRepo, nil)

	req := httptest.NewRequest("POST", "/rest/star?u=user1&p=pass&v=1.13.0&c=test&artistId=1", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.Star(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	starred, _ := ratingRepo.GetStarredArtists(context.Background(), "user1")
	if len(starred) != 1 || starred[0] != 1 {
		t.Errorf("expected artist 1 to be starred, got %v", starred)
	}
}

func TestStarAlbum(t *testing.T) {
	ratingRepo := newMockRatingRepo()
	albumRepo := &mockAlbumRepo{
		albums: []repo.Album{
			{ID: 1, Name: "Test Album"},
		},
	}

	h := newTestHandler(nil, nil, nil, nil, ratingRepo, nil, nil, albumRepo)

	req := httptest.NewRequest("POST", "/rest/star?u=user1&p=pass&v=1.13.0&c=test&albumId=1", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.Star(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	starred, _ := ratingRepo.GetStarredAlbums(context.Background(), "user1")
	if len(starred) != 1 || starred[0] != 1 {
		t.Errorf("expected album 1 to be starred, got %v", starred)
	}
}

func TestCreateBookmark(t *testing.T) {
	bookmarkRepo := &mockBookmarkRepo{bookmarks: []repo.Bookmark{}}
	mediaFileRepo := &mockMediaFileRepo{
		files: []repo.MediaFile{
			{ID: 1, Title: "Test Song", Path: "/music/test.mp3"},
		},
	}

	h := newTestHandler(nil, nil, bookmarkRepo, nil, nil, mediaFileRepo, nil, nil)

	req := httptest.NewRequest("POST", "/rest/createBookmark?u=user1&p=pass&v=1.13.0&c=test&id=1&position=30000", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.CreateBookmark(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	if len(bookmarkRepo.bookmarks) != 1 {
		t.Errorf("expected 1 bookmark, got %d", len(bookmarkRepo.bookmarks))
	}
}

func TestDeleteBookmark(t *testing.T) {
	bookmarkRepo := &mockBookmarkRepo{
		bookmarks: []repo.Bookmark{
			{ID: 1, Username: "user1", MediaFileID: 1, PositionMillis: 30000, CreatedAt: time.Now(), ChangedAt: time.Now()},
		},
	}
	mediaFileRepo := &mockMediaFileRepo{
		files: []repo.MediaFile{
			{ID: 1, Title: "Test Song", Path: "/music/test.mp3"},
		},
	}

	h := newTestHandler(nil, nil, bookmarkRepo, nil, nil, mediaFileRepo, nil, nil)

	req := httptest.NewRequest("POST", "/rest/deleteBookmark?u=user1&p=pass&v=1.13.0&c=test&id=1", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.DeleteBookmark(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestGetPlaylist(t *testing.T) {
	playlistRepo := &mockPlaylistRepo{
		playlists: []repo.Playlist{
			{ID: 1, Username: "user1", Name: "Test Playlist", IsPublic: false, CreatedAt: time.Now()},
		},
	}
	mediaFileRepo := &mockMediaFileRepo{
		files: []repo.MediaFile{
			{ID: 1, Title: "Test Song", Path: "/music/test.mp3"},
		},
	}

	h := newTestHandler(playlistRepo, nil, nil, nil, nil, mediaFileRepo, nil, nil)

	req := httptest.NewRequest("GET", "/rest/getPlaylist?u=user1&p=pass&v=1.13.0&c=test&id=1", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.GetPlaylist(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="ok"`) {
		t.Errorf("expected status='ok' in response, got: %s", body)
	}
}

func TestUpdatePlaylist(t *testing.T) {
	playlistRepo := &mockPlaylistRepo{
		playlists: []repo.Playlist{
			{ID: 0, Username: "user1", Name: "Old Name", IsPublic: false, CreatedAt: time.Now()},
		},
	}

	h := newTestHandler(playlistRepo, nil, nil, nil, nil, nil, nil, nil)

	req := httptest.NewRequest("POST", "/rest/updatePlaylist?u=user1&p=pass&v=1.13.0&c=test&id=0&name=New+Name", nil)
	ctx := context.WithValue(req.Context(), auth.UsernameKey, "user1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	h.UpdatePlaylist(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	if playlistRepo.playlists[0].Name != "New Name" {
		t.Errorf("expected playlist name to be 'New Name', got %q", playlistRepo.playlists[0].Name)
	}
}
