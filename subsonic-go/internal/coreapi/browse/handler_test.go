package browse

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/legend/subsonic-go/internal/coreapi/response"
	"github.com/legend/subsonic-go/internal/ids"
	"github.com/legend/subsonic-go/internal/repo"
)

const fixtureBasePath = "../../../testdata/contract/rest"

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join(fixtureBasePath, name+"-response.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to load fixture %s: %v", name, err)
	}
	return data
}

func normalizeXML(xmlContent []byte) []byte {
	content := strings.TrimSpace(string(xmlContent))
	lines := strings.Split(content, "\n")
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "<?xml") && !strings.HasPrefix(trimmed, "<!--") {
			result = append(result, trimmed)
		}
	}
	var final []string
	inComment := false
	for _, line := range result {
		if strings.HasPrefix(line, "<!--") {
			inComment = true
		}
		if !inComment && line != "" {
			final = append(final, line)
		}
		if strings.HasSuffix(line, "-->") {
			inComment = false
		}
	}
	return []byte(strings.Join(final, "\n"))
}

type mockMediaFolderRepo struct {
	folders []repo.MediaFolder
}

func (m *mockMediaFolderRepo) GetAll(ctx context.Context) ([]repo.MediaFolder, error) {
	return m.folders, nil
}

func (m *mockMediaFolderRepo) GetByUserID(ctx context.Context, userID string) ([]repo.MediaFolder, error) {
	return m.folders, nil
}

func (m *mockMediaFolderRepo) GetByID(ctx context.Context, id int64) (*repo.MediaFolder, error) {
	for _, f := range m.folders {
		if f.ID == id {
			return &f, nil
		}
	}
	return nil, nil
}

type mockGenreRepo struct {
	genres []repo.Genre
}

func (m *mockGenreRepo) GetAll(ctx context.Context) ([]repo.Genre, error) {
	return m.genres, nil
}

func (m *mockGenreRepo) GetByName(ctx context.Context, name string) (*repo.Genre, error) {
	for _, g := range m.genres {
		if g.Name == name {
			return &g, nil
		}
	}
	return nil, nil
}

func mockPathLookup(path string) (int64, error) {
	return 0, nil
}

func TestNewHandler(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, nil, nil, nil)
	if h == nil {
		t.Error("expected non-nil handler")
	}
}

func TestGetFirstLetter(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty string", "", "#"},
		{"starts with A", "ABBA", "A"},
		{"starts with lowercase a", "abba", "A"},
		{"starts with The followed by space", "The Beatles", "B"},
		{"Elvis Presley - no El space", "Elvis Presley", "E"},
		{"starts with La", "La Lupe", "L"},
		{"starts with number", "10cc", "#"},
		{"starts with special char", "!Band", "#"},
		{"only The without space", "The", "T"},
		{"normal name", "Pink Floyd", "P"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getFirstLetter(tt.input)
			if got != tt.expected {
				t.Errorf("getFirstLetter(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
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

func TestMediaFileToChild(t *testing.T) {
	translator := ids.NewTranslator(mockPathLookup)

	mf := repo.MediaFile{
		ID:          123,
		Title:       "Test Song",
		Artist:      "Test Artist",
		Album:       "Test Album",
		TrackNumber: 1,
		Year:        2024,
		Genre:       "Rock",
		Duration:    180,
		BitRate:     320,
		FileSize:    5000000,
		Path:        "/music/test.mp3",
		Format:      "mp3",
		MediaType:   "music",
		CreatedAt:   time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
	}

	child := mediaFileToChild(mf, translator)

	if child.Title != "Test Song" {
		t.Errorf("expected Title 'Test Song', got %q", child.Title)
	}
	if child.Artist != "Test Artist" {
		t.Errorf("expected Artist 'Test Artist', got %q", child.Artist)
	}
	if child.Album != "Test Album" {
		t.Errorf("expected Album 'Test Album', got %q", child.Album)
	}
	if child.Track != 1 {
		t.Errorf("expected Track 1, got %d", child.Track)
	}
	if child.Year != 2024 {
		t.Errorf("expected Year 2024, got %d", child.Year)
	}
	if child.Genre != "Rock" {
		t.Errorf("expected Genre 'Rock', got %q", child.Genre)
	}
	if child.Duration != 180 {
		t.Errorf("expected Duration 180, got %d", child.Duration)
	}
	if child.BitRate != 320 {
		t.Errorf("expected BitRate 320, got %d", child.BitRate)
	}
	if child.ContentType != "audio/mpeg" {
		t.Errorf("expected ContentType 'audio/mpeg', got %q", child.ContentType)
	}
	if child.Suffix != "mp3" {
		t.Errorf("expected Suffix 'mp3', got %q", child.Suffix)
	}
	if child.IsDir {
		t.Error("expected IsDir to be false for music file")
	}
	if child.IsVideo {
		t.Error("expected IsVideo to be false for music file")
	}
	if child.Type != "music" {
		t.Errorf("expected Type 'music', got %q", child.Type)
	}
	if !strings.Contains(child.Created, "2024") {
		t.Errorf("expected Created to contain '2024', got %q", child.Created)
	}
}

func TestMediaFileToChild_Directory(t *testing.T) {
	translator := ids.NewTranslator(mockPathLookup)

	mf := repo.MediaFile{
		ID:        456,
		Title:     "Test Album",
		Path:      "/music/album",
		MediaType: "directory",
	}

	child := mediaFileToChild(mf, translator)

	if !child.IsDir {
		t.Error("expected IsDir to be true for directory")
	}
}

func TestMediaFileToChild_Video(t *testing.T) {
	translator := ids.NewTranslator(mockPathLookup)

	mf := repo.MediaFile{
		ID:        789,
		Title:     "Test Video",
		Path:      "/video/test.mp4",
		MediaType: "video",
		Format:    "mp4",
	}

	child := mediaFileToChild(mf, translator)

	if !child.IsVideo {
		t.Error("expected IsVideo to be true for video file")
	}
	if child.Type != "video" {
		t.Errorf("expected Type 'video', got %q", child.Type)
	}
}

func TestGetMusicDirectory_MissingID(t *testing.T) {
	h := &Handler{
		idTranslator: ids.NewTranslator(mockPathLookup),
	}

	req := httptest.NewRequest("GET", "/rest/getMusicDirectory.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetMusicDirectory(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Error("expected failed status in response")
	}
	if !strings.Contains(body, `<error`) {
		t.Error("expected error element in response")
	}
}

func TestGetArtist_MissingID(t *testing.T) {
	h := &Handler{
		idTranslator: ids.NewTranslator(mockPathLookup),
	}

	req := httptest.NewRequest("GET", "/rest/getArtist.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetArtist(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Error("expected failed status in response")
	}
}

func TestGetAlbum_MissingID(t *testing.T) {
	h := &Handler{
		idTranslator: ids.NewTranslator(mockPathLookup),
	}

	req := httptest.NewRequest("GET", "/rest/getAlbum.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetAlbum(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Error("expected failed status in response")
	}
}

func TestGetSong_MissingID(t *testing.T) {
	h := &Handler{
		idTranslator: ids.NewTranslator(mockPathLookup),
	}

	req := httptest.NewRequest("GET", "/rest/getSong.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetSong(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Error("expected failed status in response")
	}
}

func TestGetSongsByGenre_MissingGenre(t *testing.T) {
	h := &Handler{
		idTranslator: ids.NewTranslator(mockPathLookup),
	}

	req := httptest.NewRequest("GET", "/rest/getSongsByGenre.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetSongsByGenre(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `status="failed"`) {
		t.Error("expected failed status in response")
	}
}

func TestResponse_XMLFormat(t *testing.T) {
	resp := response.MusicFoldersResponse{
		BaseResponse: response.NewSuccessResponse(),
		MusicFolders: &response.MusicFolders{
			Folders: []response.MusicFolder{
				{ID: "1", Name: "Music"},
				{ID: "2", Name: "Podcasts"},
			},
		},
	}

	data, err := xml.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	xmlStr := string(data)
	if !strings.Contains(xmlStr, `status="ok"`) {
		t.Error("expected status='ok' in XML")
	}
	if !strings.Contains(xmlStr, "musicFolders") {
		t.Error("expected musicFolders element in XML")
	}
	if !strings.Contains(xmlStr, `<musicFolder id="1" name="Music"`) {
		t.Error("expected musicFolder element with id and name attributes")
	}
}

var _ interface {
	GetMusicFolders(http.ResponseWriter, *http.Request)
	GetIndexes(http.ResponseWriter, *http.Request)
	GetMusicDirectory(http.ResponseWriter, *http.Request)
	GetGenres(http.ResponseWriter, *http.Request)
	GetArtists(http.ResponseWriter, *http.Request)
	GetArtist(http.ResponseWriter, *http.Request)
	GetAlbum(http.ResponseWriter, *http.Request)
	GetSong(http.ResponseWriter, *http.Request)
	GetSongsByGenre(http.ResponseWriter, *http.Request)
} = (*Handler)(nil)

func TestGetMusicFolders_ContractAgainstFixture(t *testing.T) {
	mockRepo := &mockMediaFolderRepo{
		folders: []repo.MediaFolder{
			{ID: 0, Name: "Music", Path: "/music"},
			{ID: 1, Name: "Podcasts", Path: "/podcasts"},
		},
	}

	translator := ids.NewTranslator(mockPathLookup)
	h := &Handler{
		mediaFolderRepo: mockRepo,
		idTranslator:    translator,
	}

	req := httptest.NewRequest("GET", "/rest/getMusicFolders.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetMusicFolders(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var actual struct {
		Status       string `xml:"status,attr"`
		Version      string `xml:"version,attr"`
		MusicFolders struct {
			Folders []struct {
				ID   string `xml:"id,attr"`
				Name string `xml:"name,attr"`
			} `xml:"musicFolder"`
		} `xml:"musicFolders"`
	}

	if err := xml.Unmarshal(rec.Body.Bytes(), &actual); err != nil {
		t.Fatalf("failed to parse handler response: %v", err)
	}

	if actual.Status != "ok" {
		t.Errorf("expected status='ok', got %q", actual.Status)
	}
	if actual.Version != "1.13.0" {
		t.Errorf("expected version='1.13.0', got %q", actual.Version)
	}
	if len(actual.MusicFolders.Folders) != 2 {
		t.Errorf("expected 2 music folders, got %d", len(actual.MusicFolders.Folders))
	}

	folder0 := actual.MusicFolders.Folders[0]
	if folder0.ID != "0" || folder0.Name != "Music" {
		t.Errorf("expected folder 0 to be id='0' name='Music', got id=%q name=%q", folder0.ID, folder0.Name)
	}

	folder1 := actual.MusicFolders.Folders[1]
	if folder1.ID != "1" || folder1.Name != "Podcasts" {
		t.Errorf("expected folder 1 to be id='1' name='Podcasts', got id=%q name=%q", folder1.ID, folder1.Name)
	}
}

func TestGetGenres_HandlerAgainstFixture(t *testing.T) {
	fixture := loadFixture(t, "getGenres")

	var expected struct {
		Status  string `xml:"status,attr"`
		Version string `xml:"version,attr"`
		Genres  struct {
			Genre []struct {
				AlbumCount int    `xml:"albumCount,attr"`
				SongCount  int    `xml:"songCount,attr"`
				Value      string `xml:",chardata"`
			} `xml:"genre"`
		} `xml:"genres"`
	}

	if err := xml.Unmarshal(normalizeXML(fixture), &expected); err != nil {
		t.Fatalf("failed to parse fixture: %v", err)
	}

	mockRepo := &mockGenreRepo{
		genres: []repo.Genre{
			{Name: "Rock", AlbumCount: 42, SongCount: 500},
			{Name: "Jazz", AlbumCount: 15, SongCount: 180},
			{Name: "Electronic", AlbumCount: 28, SongCount: 350},
		},
	}

	translator := ids.NewTranslator(mockPathLookup)
	h := &Handler{
		genreRepo:    mockRepo,
		idTranslator: translator,
	}

	req := httptest.NewRequest("GET", "/rest/getGenres.view?u=user&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetGenres(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var actual struct {
		Status  string `xml:"status,attr"`
		Version string `xml:"version,attr"`
		Genres  struct {
			Genre []struct {
				AlbumCount int    `xml:"albumCount,attr"`
				SongCount  int    `xml:"songCount,attr"`
				Value      string `xml:",chardata"`
			} `xml:"genre"`
		} `xml:"genres"`
	}

	if err := xml.Unmarshal(rec.Body.Bytes(), &actual); err != nil {
		t.Fatalf("failed to parse handler response: %v", err)
	}

	if actual.Status != expected.Status {
		t.Errorf("expected status=%q, got %q", expected.Status, actual.Status)
	}
	if actual.Version != expected.Version {
		t.Errorf("expected version=%q, got %q", expected.Version, actual.Version)
	}
	if len(actual.Genres.Genre) != len(expected.Genres.Genre) {
		t.Errorf("expected %d genres, got %d", len(expected.Genres.Genre), len(actual.Genres.Genre))
		return
	}

	for i := range expected.Genres.Genre {
		exp := expected.Genres.Genre[i]
		act := actual.Genres.Genre[i]
		if act.Value != exp.Value {
			t.Errorf("genre %d: expected value=%q, got %q", i, exp.Value, act.Value)
		}
		if act.AlbumCount != exp.AlbumCount {
			t.Errorf("genre %d: expected albumCount=%d, got %d", i, exp.AlbumCount, act.AlbumCount)
		}
		if act.SongCount != exp.SongCount {
			t.Errorf("genre %d: expected songCount=%d, got %d", i, exp.SongCount, act.SongCount)
		}
	}
}

type mockIndexRepo struct {
	indexes *repo.Indexes
}

func (m *mockIndexRepo) GetIndexes(ctx context.Context, folderID *int64) (*repo.Indexes, error) {
	return m.indexes, nil
}

func TestGetIndexes_HandlerAgainstFixture(t *testing.T) {
	fixture := loadFixture(t, "getIndexes")

	var expected struct {
		Status  string `xml:"status,attr"`
		Version string `xml:"version,attr"`
		Indexes struct {
			IgnoredArticles string `xml:"ignoredArticles,attr"`
			Index           []struct {
				Name    string `xml:"name,attr"`
				Artists []struct {
					ID   string `xml:"id,attr"`
					Name string `xml:"name,attr"`
				} `xml:"artist"`
			} `xml:"index"`
		} `xml:"indexes"`
	}

	if err := xml.Unmarshal(normalizeXML(fixture), &expected); err != nil {
		t.Fatalf("failed to parse fixture: %v", err)
	}

	mockRepo := &mockIndexRepo{
		indexes: &repo.Indexes{
			IgnoredArticles: "The El La Los Las Le Les",
			Indexes: []repo.IndexEntry{
				{Name: "A", Artists: []repo.Artist{
					{ID: 1, Name: "ABBA"},
					{ID: 2, Name: "AC/DC"},
					{ID: 3, Name: "Adele"},
				}},
				{Name: "B", Artists: []repo.Artist{
					{ID: 10, Name: "The Beatles"},
					{ID: 11, Name: "Beyonce"},
				}},
			},
		},
	}

	translator := ids.NewTranslator(mockPathLookup)
	h := &Handler{
		indexRepo:    mockRepo,
		idTranslator: translator,
	}

	req := httptest.NewRequest("GET", "/rest/getIndexes.view?u=user&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetIndexes(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var actual struct {
		Status  string `xml:"status,attr"`
		Version string `xml:"version,attr"`
		Indexes struct {
			IgnoredArticles string `xml:"ignoredArticles,attr"`
			Index           []struct {
				Name    string `xml:"name,attr"`
				Artists []struct {
					ID   string `xml:"id,attr"`
					Name string `xml:"name,attr"`
				} `xml:"artist"`
			} `xml:"index"`
		} `xml:"indexes"`
	}

	if err := xml.Unmarshal(rec.Body.Bytes(), &actual); err != nil {
		t.Fatalf("failed to parse handler response: %v", err)
	}

	if actual.Status != expected.Status {
		t.Errorf("expected status=%q, got %q", expected.Status, actual.Status)
	}
	if actual.Version != expected.Version {
		t.Errorf("expected version=%q, got %q", expected.Version, actual.Version)
	}
	if actual.Indexes.IgnoredArticles != expected.Indexes.IgnoredArticles {
		t.Errorf("expected ignoredArticles=%q, got %q", expected.Indexes.IgnoredArticles, actual.Indexes.IgnoredArticles)
	}
	if len(actual.Indexes.Index) != len(expected.Indexes.Index) {
		t.Errorf("expected %d index groups, got %d", len(expected.Indexes.Index), len(actual.Indexes.Index))
		return
	}

	for i, expIdx := range expected.Indexes.Index {
		actIdx := actual.Indexes.Index[i]
		if actIdx.Name != expIdx.Name {
			t.Errorf("index %d: expected name=%q, got %q", i, expIdx.Name, actIdx.Name)
		}
		if len(actIdx.Artists) != len(expIdx.Artists) {
			t.Errorf("index %d: expected %d artists, got %d", i, len(expIdx.Artists), len(actIdx.Artists))
			continue
		}
		for j, expArtist := range expIdx.Artists {
			actArtist := actIdx.Artists[j]
			if actArtist.ID != expArtist.ID {
				t.Errorf("index %d artist %d: expected id=%q, got %q", i, j, expArtist.ID, actArtist.ID)
			}
			if actArtist.Name != expArtist.Name {
				t.Errorf("index %d artist %d: expected name=%q, got %q", i, j, expArtist.Name, actArtist.Name)
			}
		}
	}
}

type mockMediaFileRepo struct {
	files    map[int64]*repo.MediaFile
	children map[string][]repo.MediaFile
	byAlbum  map[int64][]repo.MediaFile
	byGenre  map[string][]repo.MediaFile
	byPath   map[string]*repo.MediaFile
}

func (m *mockMediaFileRepo) GetByID(ctx context.Context, id int64) (*repo.MediaFile, error) {
	return m.files[id], nil
}

func (m *mockMediaFileRepo) GetChildren(ctx context.Context, parentPath string) ([]repo.MediaFile, error) {
	return m.children[parentPath], nil
}

func (m *mockMediaFileRepo) GetByPath(ctx context.Context, path string) (*repo.MediaFile, error) {
	return m.byPath[path], nil
}

func (m *mockMediaFileRepo) GetByAlbumID(ctx context.Context, albumID int64) ([]repo.MediaFile, error) {
	return m.byAlbum[albumID], nil
}

func (m *mockMediaFileRepo) GetByGenre(ctx context.Context, genre string, offset, count int) ([]repo.MediaFile, error) {
	return m.byGenre[genre], nil
}

func TestGetMusicDirectory_HandlerAgainstFixture(t *testing.T) {
	fixture := loadFixture(t, "getMusicDirectory")

	var expected struct {
		Status    string `xml:"status,attr"`
		Version   string `xml:"version,attr"`
		Directory struct {
			ID       string `xml:"id,attr"`
			Name     string `xml:"name,attr"`
			Children []struct {
				ID          string `xml:"id,attr"`
				Parent      string `xml:"parent,attr"`
				IsDir       bool   `xml:"isDir,attr"`
				Title       string `xml:"title,attr"`
				Album       string `xml:"album,attr"`
				Artist      string `xml:"artist,attr"`
				Path        string `xml:"path,attr"`
				Size        int    `xml:"size,attr"`
				ContentType string `xml:"contentType,attr"`
				Suffix      string `xml:"suffix,attr"`
				Duration    int    `xml:"duration,attr"`
				BitRate     int    `xml:"bitRate,attr"`
				Track       int    `xml:"track,attr"`
				Year        int    `xml:"year,attr"`
				Genre       string `xml:"genre,attr"`
			} `xml:"child"`
		} `xml:"directory"`
	}

	if err := xml.Unmarshal(normalizeXML(fixture), &expected); err != nil {
		t.Fatalf("failed to parse fixture: %v", err)
	}

	createdAt := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	mockRepo := &mockMediaFileRepo{
		files: map[int64]*repo.MediaFile{
			1: {ID: 1, Title: "Music", Path: "Music", MediaType: "directory", ParentPath: ""},
		},
		children: map[string][]repo.MediaFile{
			"Music": {
				{ID: 2, Title: "Albums", Path: "Music/Albums", MediaType: "directory", ParentPath: "Music", Album: "Albums", Artist: "Various Artists", CoverArtPath: "Music/Albums", CreatedAt: createdAt},
				{ID: 3, Title: "Sample Track", Path: "Music/sample-track.mp3", MediaType: "music", ParentPath: "Music", Album: "Greatest Hits", Artist: "Sample Artist", CoverArtPath: "Music/sample-track.mp3", FileSize: 5000000, Duration: 210, BitRate: 192, TrackNumber: 1, Year: 2020, Genre: "Rock", Format: "mp3", CreatedAt: createdAt},
			},
		},
		byPath: map[string]*repo.MediaFile{},
	}

	translator := ids.NewTranslator(func(path string) (int64, error) {
		switch path {
		case "Music":
			return 1, nil
		case "Music/Albums":
			return 2, nil
		case "Music/sample-track.mp3":
			return 3, nil
		default:
			return 0, nil
		}
	})
	h := &Handler{
		mediaFileRepo: mockRepo,
		idTranslator:  translator,
	}

	req := httptest.NewRequest("GET", "/rest/getMusicDirectory.view?id=1&u=user&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.GetMusicDirectory(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var actual struct {
		Status    string `xml:"status,attr"`
		Version   string `xml:"version,attr"`
		Directory struct {
			ID       string `xml:"id,attr"`
			Name     string `xml:"name,attr"`
			Children []struct {
				ID          string `xml:"id,attr"`
				Parent      string `xml:"parent,attr"`
				IsDir       bool   `xml:"isDir,attr"`
				Title       string `xml:"title,attr"`
				Album       string `xml:"album,attr"`
				Artist      string `xml:"artist,attr"`
				Path        string `xml:"path,attr"`
				Size        int    `xml:"size,attr"`
				ContentType string `xml:"contentType,attr"`
				Suffix      string `xml:"suffix,attr"`
				Duration    int    `xml:"duration,attr"`
				BitRate     int    `xml:"bitRate,attr"`
				Track       int    `xml:"track,attr"`
				Year        int    `xml:"year,attr"`
				Genre       string `xml:"genre,attr"`
			} `xml:"child"`
		} `xml:"directory"`
	}

	if err := xml.Unmarshal(rec.Body.Bytes(), &actual); err != nil {
		t.Fatalf("failed to parse handler response: %v", err)
	}

	if actual.Status != expected.Status {
		t.Errorf("expected status=%q, got %q", expected.Status, actual.Status)
	}
	if actual.Version != expected.Version {
		t.Errorf("expected version=%q, got %q", expected.Version, actual.Version)
	}
	if actual.Directory.ID != expected.Directory.ID {
		t.Errorf("expected directory id=%q, got %q", expected.Directory.ID, actual.Directory.ID)
	}
	if actual.Directory.Name != expected.Directory.Name {
		t.Errorf("expected directory name=%q, got %q", expected.Directory.Name, actual.Directory.Name)
	}
	if len(actual.Directory.Children) != len(expected.Directory.Children) {
		t.Errorf("expected %d children, got %d", len(expected.Directory.Children), len(actual.Directory.Children))
		return
	}

	for i, expChild := range expected.Directory.Children {
		actChild := actual.Directory.Children[i]
		if actChild.IsDir != expChild.IsDir {
			t.Errorf("child %d: expected isDir=%v, got %v", i, expChild.IsDir, actChild.IsDir)
		}
		if actChild.Title != expChild.Title {
			t.Errorf("child %d: expected title=%q, got %q", i, expChild.Title, actChild.Title)
		}
		if actChild.Album != expChild.Album {
			t.Errorf("child %d: expected album=%q, got %q", i, expChild.Album, actChild.Album)
		}
		if actChild.Artist != expChild.Artist {
			t.Errorf("child %d: expected artist=%q, got %q", i, expChild.Artist, actChild.Artist)
		}
		if !expChild.IsDir {
			if actChild.ContentType != expChild.ContentType {
				t.Errorf("child %d: expected contentType=%q, got %q", i, expChild.ContentType, actChild.ContentType)
			}
			if actChild.Suffix != expChild.Suffix {
				t.Errorf("child %d: expected suffix=%q, got %q", i, expChild.Suffix, actChild.Suffix)
			}
		}
	}
}
