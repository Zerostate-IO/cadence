package search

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
	return []byte(strings.Join(result, "\n"))
}

func mockPathLookup(path string) (int64, error) {
	return 0, nil
}

type mockSearcher struct {
	result *repo.SearchResult
	err    error
}

func (m *mockSearcher) Search(ctx context.Context, query string, artistCount, albumCount, songCount int) (*repo.SearchResult, error) {
	return m.result, m.err
}

type mockMediaSearcher struct {
	songs     []repo.MediaFile
	totalHits int
	err       error
}

func (m *mockMediaSearcher) Search(ctx context.Context, query string, offset, count int) ([]repo.MediaFile, int, error) {
	return m.songs, m.totalHits, m.err
}

func TestNewHandler(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, nil)
	if h == nil {
		t.Error("expected non-nil handler")
	}
}

func TestSearch_MissingQuery(t *testing.T) {
	h := &Handler{
		idTranslator: ids.NewTranslator(mockPathLookup),
	}

	req := httptest.NewRequest("GET", "/rest/search.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.Search(rec, req)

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

func TestSearch2_MissingQuery(t *testing.T) {
	h := &Handler{
		idTranslator: ids.NewTranslator(mockPathLookup),
	}

	req := httptest.NewRequest("GET", "/rest/search2.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.Search2(rec, req)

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

func TestSearch3_MissingQuery(t *testing.T) {
	h := &Handler{
		idTranslator: ids.NewTranslator(mockPathLookup),
	}

	req := httptest.NewRequest("GET", "/rest/search3.view?u=test&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.Search3(rec, req)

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
		TrackNumber: 5,
		Year:        2023,
		Genre:       "Electronic",
		Duration:    240,
		BitRate:     256,
		FileSize:    6000000,
		Path:        "/music/test.flac",
		Format:      "flac",
		MediaType:   "music",
		CreatedAt:   time.Date(2023, 6, 15, 12, 0, 0, 0, time.UTC),
	}

	child := mediaFileToChild(mf, translator)

	if child.Title != "Test Song" {
		t.Errorf("expected Title 'Test Song', got %q", child.Title)
	}
	if child.ContentType != "audio/flac" {
		t.Errorf("expected ContentType 'audio/flac', got %q", child.ContentType)
	}
	if child.Suffix != "flac" {
		t.Errorf("expected Suffix 'flac', got %q", child.Suffix)
	}
}

func TestSearchResponse_XMLEncoding(t *testing.T) {
	resp := response.SearchResponse{
		BaseResponse: response.NewSuccessResponse(),
		SearchResult: &response.SearchResult{
			Offset:    0,
			TotalHits: 1,
			Matches: []response.Child{
				{ID: "100", Title: "Match 1", IsDir: false},
			},
		},
	}

	data, err := xml.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	xmlStr := string(data)
	if !strings.Contains(xmlStr, `status="ok"`) {
		t.Error("expected status='ok'")
	}
	if !strings.Contains(xmlStr, "searchResult") {
		t.Error("expected searchResult element")
	}
}

func TestSearch2Response_XMLEncoding(t *testing.T) {
	resp := response.Search2Response{
		BaseResponse: response.NewSuccessResponse(),
		SearchResult2: &response.SearchResult2{
			Artists: []response.Artist{
				{ID: "1", Name: "Artist 1"},
			},
		},
	}

	data, err := xml.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	xmlStr := string(data)
	if !strings.Contains(xmlStr, "searchResult2") {
		t.Error("expected searchResult2 element")
	}
	if !strings.Contains(xmlStr, "<artist") {
		t.Error("expected artist element")
	}
}

func TestSearch3Response_XMLEncoding(t *testing.T) {
	resp := response.Search3Response{
		BaseResponse: response.NewSuccessResponse(),
		SearchResult3: &response.SearchResult3{
			Artists: []response.ArtistID3{
				{ID: "1", Name: "Artist 1", AlbumCount: 5},
			},
		},
	}

	data, err := xml.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	xmlStr := string(data)
	if !strings.Contains(xmlStr, "searchResult3") {
		t.Error("expected searchResult3 element")
	}
	if !strings.Contains(xmlStr, "<artist") {
		t.Error("expected artist element (ID3)")
	}
}

func TestSearch2_FixtureStructure(t *testing.T) {
	fixture := loadFixture(t, "search2")

	var fixtureResp struct {
		XMLName xml.Name `xml:"subsonic-response"`
		Status  string   `xml:"status,attr"`
		Version string   `xml:"version,attr"`
		Result  struct {
			Artists []struct {
				ID   string `xml:"id,attr"`
				Name string `xml:"name,attr"`
			} `xml:"artist"`
			Children []struct {
				ID       string `xml:"id,attr"`
				Title    string `xml:"title,attr"`
				IsDir    bool   `xml:"isDir,attr"`
				Album    string `xml:"album,attr,omitempty"`
				Artist   string `xml:"artist,attr,omitempty"`
				Track    int    `xml:"track,attr,omitempty"`
				Year     int    `xml:"year,attr,omitempty"`
				Genre    string `xml:"genre,attr,omitempty"`
				Duration int    `xml:"duration,attr,omitempty"`
				BitRate  int    `xml:"bitRate,attr,omitempty"`
			} `xml:"child"`
		} `xml:"searchResult2"`
	}

	if err := xml.Unmarshal(normalizeXML(fixture), &fixtureResp); err != nil {
		t.Fatalf("failed to parse fixture: %v", err)
	}

	if fixtureResp.Status != "ok" {
		t.Errorf("expected status='ok', got %q", fixtureResp.Status)
	}
	if fixtureResp.Version != "1.13.0" {
		t.Errorf("expected version='1.13.0', got %q", fixtureResp.Version)
	}
	if len(fixtureResp.Result.Artists) != 2 {
		t.Errorf("expected 2 artists in fixture, got %d", len(fixtureResp.Result.Artists))
	}
	if fixtureResp.Result.Artists[0].Name != "The Beatles" {
		t.Errorf("expected first artist='The Beatles', got %q", fixtureResp.Result.Artists[0].Name)
	}

	var albumCount, songCount int
	for _, c := range fixtureResp.Result.Children {
		if c.IsDir {
			albumCount++
		} else {
			songCount++
		}
	}
	if albumCount != 2 {
		t.Errorf("expected 2 album children in fixture, got %d", albumCount)
	}
	if songCount != 2 {
		t.Errorf("expected 2 song children in fixture, got %d", songCount)
	}
}

func TestSearch3_FixtureStructure(t *testing.T) {
	fixture := loadFixture(t, "search3")

	var parsedResp struct {
		XMLName xml.Name `xml:"subsonic-response"`
		Status  string   `xml:"status,attr"`
		Version string   `xml:"version,attr"`
		Result  struct {
			Artists []struct {
				ID         string `xml:"id,attr"`
				Name       string `xml:"name,attr"`
				AlbumCount int    `xml:"albumCount,attr"`
			} `xml:"artist"`
			Albums []struct {
				ID        string `xml:"id,attr"`
				Name      string `xml:"name,attr"`
				Artist    string `xml:"artist,attr"`
				SongCount int    `xml:"songCount,attr"`
				Year      int    `xml:"year,attr"`
				Genre     string `xml:"genre,attr"`
			} `xml:"album"`
			Songs []struct {
				ID          string `xml:"id,attr"`
				Title       string `xml:"title,attr"`
				Album       string `xml:"album,attr"`
				Artist      string `xml:"artist,attr"`
				ContentType string `xml:"contentType,attr"`
				Suffix      string `xml:"suffix,attr"`
				Type        string `xml:"type,attr"`
			} `xml:"song"`
		} `xml:"searchResult3"`
	}

	if err := xml.Unmarshal(normalizeXML(fixture), &parsedResp); err != nil {
		t.Fatalf("failed to parse fixture: %v", err)
	}

	if parsedResp.Status != "ok" {
		t.Errorf("expected status='ok', got %q", parsedResp.Status)
	}
	if parsedResp.Version != "1.13.0" {
		t.Errorf("expected version='1.13.0', got %q", parsedResp.Version)
	}
	if len(parsedResp.Result.Artists) != 2 {
		t.Errorf("expected 2 artists in fixture, got %d", len(parsedResp.Result.Artists))
	}
	if parsedResp.Result.Artists[0].Name != "The Beatles" {
		t.Errorf("expected first artist='The Beatles', got %q", parsedResp.Result.Artists[0].Name)
	}
	if parsedResp.Result.Artists[0].AlbumCount != 12 {
		t.Errorf("expected albumCount=12, got %d", parsedResp.Result.Artists[0].AlbumCount)
	}
	if len(parsedResp.Result.Albums) != 2 {
		t.Errorf("expected 2 albums in fixture, got %d", len(parsedResp.Result.Albums))
	}
	if len(parsedResp.Result.Songs) < 1 {
		t.Errorf("expected at least 1 song in fixture, got %d", len(parsedResp.Result.Songs))
	}
	if parsedResp.Result.Songs[0].ContentType != "audio/mpeg" {
		t.Errorf("expected contentType='audio/mpeg', got %q", parsedResp.Result.Songs[0].ContentType)
	}
	if parsedResp.Result.Songs[0].Suffix != "mp3" {
		t.Errorf("expected suffix='mp3', got %q", parsedResp.Result.Songs[0].Suffix)
	}
	if parsedResp.Result.Songs[0].Type != "music" {
		t.Errorf("expected type='music', got %q", parsedResp.Result.Songs[0].Type)
	}
}

func TestHandler_Interface(t *testing.T) {
	var _ interface {
		Search(http.ResponseWriter, *http.Request)
		Search2(http.ResponseWriter, *http.Request)
		Search3(http.ResponseWriter, *http.Request)
	} = (*Handler)(nil)
}

func TestSearch2_HandlerAgainstFixture(t *testing.T) {
	fixture := normalizeXML(loadFixture(t, "search2"))

	var expected struct {
		Status  string `xml:"status,attr"`
		Version string `xml:"version,attr"`
		Result  struct {
			Artists []struct {
				ID   string `xml:"id,attr"`
				Name string `xml:"name,attr"`
			} `xml:"artist"`
			Children []struct {
				ID       string `xml:"id,attr"`
				Title    string `xml:"title,attr"`
				IsDir    bool   `xml:"isDir,attr"`
				Artist   string `xml:"artist,attr,omitempty"`
				Album    string `xml:"album,attr,omitempty"`
				Track    int    `xml:"track,attr,omitempty"`
				Year     int    `xml:"year,attr,omitempty"`
				Genre    string `xml:"genre,attr,omitempty"`
				Duration int    `xml:"duration,attr,omitempty"`
				BitRate  int    `xml:"bitRate,attr,omitempty"`
			} `xml:"child"`
		} `xml:"searchResult2"`
	}
	if err := xml.Unmarshal(fixture, &expected); err != nil {
		t.Fatalf("failed to parse fixture: %v", err)
	}

	mockSearcher := &mockSearcher{
		result: &repo.SearchResult{
			Artists: []repo.Artist{
				{ID: 1, Name: "The Beatles"},
				{ID: 2, Name: "Pink Floyd"},
			},
			Albums: []repo.Album{
				{ID: 100, Name: "Abbey Road", Artist: "The Beatles"},
				{ID: 101, Name: "The Dark Side of the Moon", Artist: "Pink Floyd"},
			},
			Songs: []repo.MediaFile{
				{ID: 1000, Title: "Come Together", Artist: "The Beatles", Album: "Abbey Road", TrackNumber: 1, Year: 1969, Genre: "Rock", Duration: 259, BitRate: 320, Format: "mp3", MediaType: "music"},
				{ID: 1001, Title: "Speak to Me", Artist: "Pink Floyd", Album: "The Dark Side of the Moon", TrackNumber: 1, Year: 1973, Genre: "Progressive Rock", Duration: 90, BitRate: 320, Format: "mp3", MediaType: "music"},
			},
		},
	}

	translator := ids.NewTranslator(mockPathLookup)
	h := &Handler{
		searcher:     mockSearcher,
		idTranslator: translator,
	}

	req := httptest.NewRequest("GET", "/rest/search2.view?query=test&u=user&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.Search2(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var actual struct {
		Status  string `xml:"status,attr"`
		Version string `xml:"version,attr"`
		Result  struct {
			Artists []struct {
				ID   string `xml:"id,attr"`
				Name string `xml:"name,attr"`
			} `xml:"artist"`
			Children []struct {
				ID       string `xml:"id,attr"`
				Title    string `xml:"title,attr"`
				IsDir    bool   `xml:"isDir,attr"`
				Artist   string `xml:"artist,attr,omitempty"`
				Album    string `xml:"album,attr,omitempty"`
				Track    int    `xml:"track,attr,omitempty"`
				Year     int    `xml:"year,attr,omitempty"`
				Genre    string `xml:"genre,attr,omitempty"`
				Duration int    `xml:"duration,attr,omitempty"`
				BitRate  int    `xml:"bitRate,attr,omitempty"`
			} `xml:"child"`
		} `xml:"searchResult2"`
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

	if len(actual.Result.Artists) != len(expected.Result.Artists) {
		t.Errorf("expected %d artists, got %d", len(expected.Result.Artists), len(actual.Result.Artists))
	} else {
		for i, a := range actual.Result.Artists {
			exp := expected.Result.Artists[i]
			if a.Name != exp.Name {
				t.Errorf("artist[%d]: expected name=%q, got %q", i, exp.Name, a.Name)
			}
		}
	}

	var actualAlbums, actualSongs int
	for _, c := range actual.Result.Children {
		if c.IsDir {
			actualAlbums++
		} else {
			actualSongs++
		}
	}

	var expectedAlbums, expectedSongs int
	for _, c := range expected.Result.Children {
		if c.IsDir {
			expectedAlbums++
		} else {
			expectedSongs++
		}
	}

	if actualAlbums != expectedAlbums {
		t.Errorf("expected %d albums, got %d", expectedAlbums, actualAlbums)
	}
	if actualSongs != expectedSongs {
		t.Errorf("expected %d songs, got %d", expectedSongs, actualSongs)
	}

	if len(actual.Result.Children) >= 3 && len(expected.Result.Children) >= 3 {
		song := actual.Result.Children[2]
		expSong := expected.Result.Children[2]
		if song.Title != expSong.Title {
			t.Errorf("first song: expected title=%q, got %q", expSong.Title, song.Title)
		}
		if song.Artist != expSong.Artist {
			t.Errorf("first song: expected artist=%q, got %q", expSong.Artist, song.Artist)
		}
	}
}

func TestSearch3_HandlerAgainstFixture(t *testing.T) {
	fixture := normalizeXML(loadFixture(t, "search3"))

	var expected struct {
		Status  string `xml:"status,attr"`
		Version string `xml:"version,attr"`
		Result  struct {
			Artists []struct {
				ID         string `xml:"id,attr"`
				Name       string `xml:"name,attr"`
				AlbumCount int    `xml:"albumCount,attr"`
			} `xml:"artist"`
			Albums []struct {
				ID        string `xml:"id,attr"`
				Name      string `xml:"name,attr"`
				Artist    string `xml:"artist,attr"`
				SongCount int    `xml:"songCount,attr"`
				Year      int    `xml:"year,attr"`
				Genre     string `xml:"genre,attr"`
			} `xml:"album"`
			Songs []struct {
				ID          string `xml:"id,attr"`
				Title       string `xml:"title,attr"`
				Album       string `xml:"album,attr"`
				Artist      string `xml:"artist,attr"`
				ContentType string `xml:"contentType,attr"`
				Suffix      string `xml:"suffix,attr"`
				Type        string `xml:"type,attr"`
			} `xml:"song"`
		} `xml:"searchResult3"`
	}
	if err := xml.Unmarshal(fixture, &expected); err != nil {
		t.Fatalf("failed to parse fixture: %v", err)
	}

	mockSearcher := &mockSearcher{
		result: &repo.SearchResult{
			Artists: []repo.Artist{
				{ID: 1, Name: "The Beatles", AlbumCount: 12},
				{ID: 2, Name: "Pink Floyd", AlbumCount: 14},
			},
			Albums: []repo.Album{
				{ID: 100, Name: "Abbey Road", Artist: "The Beatles", SongCount: 17, Year: 1969, Genre: "Rock"},
				{ID: 101, Name: "The Dark Side of the Moon", Artist: "Pink Floyd", SongCount: 10, Year: 1973, Genre: "Progressive Rock"},
			},
			Songs: []repo.MediaFile{
				{ID: 1000, Title: "Come Together", Artist: "The Beatles", Album: "Abbey Road", Format: "mp3", MediaType: "music"},
			},
		},
	}

	translator := ids.NewTranslator(mockPathLookup)
	h := &Handler{
		searcher:     mockSearcher,
		idTranslator: translator,
	}

	req := httptest.NewRequest("GET", "/rest/search3.view?query=test&u=user&p=pass&v=1.13.0&c=test", nil)
	rec := httptest.NewRecorder()

	h.Search3(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var actual struct {
		Status  string `xml:"status,attr"`
		Version string `xml:"version,attr"`
		Result  struct {
			Artists []struct {
				ID         string `xml:"id,attr"`
				Name       string `xml:"name,attr"`
				AlbumCount int    `xml:"albumCount,attr"`
			} `xml:"artist"`
			Albums []struct {
				ID        string `xml:"id,attr"`
				Name      string `xml:"name,attr"`
				Artist    string `xml:"artist,attr"`
				SongCount int    `xml:"songCount,attr"`
				Year      int    `xml:"year,attr"`
				Genre     string `xml:"genre,attr"`
			} `xml:"album"`
			Songs []struct {
				ID          string `xml:"id,attr"`
				Title       string `xml:"title,attr"`
				Album       string `xml:"album,attr"`
				Artist      string `xml:"artist,attr"`
				ContentType string `xml:"contentType,attr"`
				Suffix      string `xml:"suffix,attr"`
				Type        string `xml:"type,attr"`
			} `xml:"song"`
		} `xml:"searchResult3"`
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

	if len(actual.Result.Artists) != len(expected.Result.Artists) {
		t.Errorf("expected %d artists, got %d", len(expected.Result.Artists), len(actual.Result.Artists))
	} else {
		for i, a := range actual.Result.Artists {
			exp := expected.Result.Artists[i]
			if a.Name != exp.Name {
				t.Errorf("artist[%d]: expected name=%q, got %q", i, exp.Name, a.Name)
			}
			if a.AlbumCount != exp.AlbumCount {
				t.Errorf("artist[%d]: expected albumCount=%d, got %d", i, exp.AlbumCount, a.AlbumCount)
			}
		}
	}

	if len(actual.Result.Albums) != len(expected.Result.Albums) {
		t.Errorf("expected %d albums, got %d", len(expected.Result.Albums), len(actual.Result.Albums))
	} else {
		for i, a := range actual.Result.Albums {
			exp := expected.Result.Albums[i]
			if a.Name != exp.Name {
				t.Errorf("album[%d]: expected name=%q, got %q", i, exp.Name, a.Name)
			}
			if a.Artist != exp.Artist {
				t.Errorf("album[%d]: expected artist=%q, got %q", i, exp.Artist, a.Artist)
			}
			if a.SongCount != exp.SongCount {
				t.Errorf("album[%d]: expected songCount=%d, got %d", i, exp.SongCount, a.SongCount)
			}
		}
	}

	if len(actual.Result.Songs) > 0 && len(expected.Result.Songs) > 0 {
		song := actual.Result.Songs[0]
		expSong := expected.Result.Songs[0]
		if song.ContentType != expSong.ContentType {
			t.Errorf("song: expected contentType=%q, got %q", expSong.ContentType, song.ContentType)
		}
		if song.Suffix != expSong.Suffix {
			t.Errorf("song: expected suffix=%q, got %q", expSong.Suffix, song.Suffix)
		}
		if song.Type != expSong.Type {
			t.Errorf("song: expected type=%q, got %q", expSong.Type, song.Type)
		}
	}
}
