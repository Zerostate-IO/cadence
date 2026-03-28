// Package search implements the search API endpoints.
// These endpoints provide search functionality for artists, albums, and songs.
package search

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/legend/subsonic-go/internal/auth"
	"github.com/legend/subsonic-go/internal/coreapi/response"
	"github.com/legend/subsonic-go/internal/ids"
	"github.com/legend/subsonic-go/internal/repo"
)

// Searcher defines the interface for search operations.
type Searcher interface {
	Search(ctx context.Context, query string, artistCount, albumCount, songCount int) (*repo.SearchResult, error)
}

// MediaSearcher defines the interface for media file search operations.
type MediaSearcher interface {
	Search(ctx context.Context, query string, offset, count int) ([]repo.MediaFile, int, error)
}

// Handler provides search API handlers.
type Handler struct {
	searcher      Searcher
	mediaSearcher MediaSearcher
	idTranslator  *ids.Translator
}

// NewHandler creates a new search handler.
func NewHandler(
	searchRepo *repo.SearchRepository,
	artistRepo *repo.ArtistRepository,
	albumRepo *repo.AlbumRepository,
	mediaFileRepo *repo.MediaFileRepository,
	idTranslator *ids.Translator,
) *Handler {
	return &Handler{
		searcher:      searchRepo,
		mediaSearcher: mediaFileRepo,
		idTranslator:  idTranslator,
	}
}

// Search performs a search (deprecated endpoint, returns matches only).
// This endpoint returns only songs as matches in a flat list.
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		query = r.URL.Query().Get("any")
	}
	if query == "" {
		auth.WriteError(w, r, fmt.Errorf("missing query parameter"))
		return
	}

	// Parse pagination parameters
	offset := 0
	if o := r.URL.Query().Get("offset"); o != "" {
		if val, err := strconv.Atoi(o); err == nil && val >= 0 {
			offset = val
		}
	}

	count := 20
	if c := r.URL.Query().Get("count"); c != "" {
		if val, err := strconv.Atoi(c); err == nil && val > 0 {
			count = val
		}
	}

	// For the deprecated search endpoint, we only search songs
	songs, totalHits, err := h.mediaSearcher.Search(r.Context(), query, offset, count)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("search failed: %w", err))
		return
	}

	// Convert songs to matches
	var matches []response.Child
	for _, song := range songs {
		matches = append(matches, mediaFileToChild(song, h.idTranslator))
	}

	resp := response.SearchResponse{
		BaseResponse: response.NewSuccessResponse(),
		SearchResult: &response.SearchResult{
			Offset:    offset,
			TotalHits: totalHits,
			Matches:   matches,
		},
	}

	auth.WriteXMLResponse(w, r, resp)
}

// Search2 performs a search returning artists, albums, and songs (legacy format).
// Artists use the legacy Artist format, albums and songs use Child.
func (h *Handler) Search2(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	query := r.URL.Query().Get("query")
	if query == "" {
		query = r.URL.Query().Get("any")
	}
	if query == "" {
		auth.WriteError(w, r, fmt.Errorf("missing query parameter"))
		return
	}

	// Parse result limits
	artistCount := 20
	if c := r.URL.Query().Get("artistCount"); c != "" {
		if val, err := strconv.Atoi(c); err == nil && val >= 0 {
			artistCount = val
		}
	}

	albumCount := 20
	if c := r.URL.Query().Get("albumCount"); c != "" {
		if val, err := strconv.Atoi(c); err == nil && val >= 0 {
			albumCount = val
		}
	}

	songCount := 20
	if c := r.URL.Query().Get("songCount"); c != "" {
		if val, err := strconv.Atoi(c); err == nil && val >= 0 {
			songCount = val
		}
	}

	// Perform combined search
	result, err := h.searcher.Search(ctx, query, artistCount, albumCount, songCount)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("search failed: %w", err))
		return
	}

	// Convert artists to legacy format
	var artists []response.Artist
	for _, a := range result.Artists {
		artists = append(artists, response.Artist{
			ID:   h.idTranslator.ToExternal(a.ID),
			Name: a.Name,
		})
	}

	// Convert albums to Child (with isDir=true)
	var children []response.Child
	for _, a := range result.Albums {
		child := response.Child{
			ID:     h.idTranslator.ToExternal(a.ID),
			Title:  a.Name,
			IsDir:  true,
			Album:  a.Name,
			Artist: a.Artist,
			Year:   a.Year,
			Genre:  a.Genre,
		}
		if a.CoverArtPath != "" {
			child.CoverArt = ids.AlbumCoverArtPrefix + h.idTranslator.ToExternal(a.ID)
		}
		children = append(children, child)
	}

	for _, s := range result.Songs {
		children = append(children, mediaFileToChild(s, h.idTranslator))
	}

	resp := response.Search2Response{
		BaseResponse: response.NewSuccessResponse(),
		SearchResult2: &response.SearchResult2{
			Artists:  artists,
			Children: children,
		},
	}

	auth.WriteXMLResponse(w, r, resp)
}

// Search3 performs a search returning artists, albums, and songs (ID3 format).
// All entities use ID3 tag-based formats.
func (h *Handler) Search3(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	query := r.URL.Query().Get("query")
	if query == "" {
		query = r.URL.Query().Get("any")
	}
	if query == "" {
		auth.WriteError(w, r, fmt.Errorf("missing query parameter"))
		return
	}

	// Parse result limits
	artistCount := 20
	if c := r.URL.Query().Get("artistCount"); c != "" {
		if val, err := strconv.Atoi(c); err == nil && val >= 0 {
			artistCount = val
		}
	}

	albumCount := 20
	if c := r.URL.Query().Get("albumCount"); c != "" {
		if val, err := strconv.Atoi(c); err == nil && val >= 0 {
			albumCount = val
		}
	}

	songCount := 20
	if c := r.URL.Query().Get("songCount"); c != "" {
		if val, err := strconv.Atoi(c); err == nil && val >= 0 {
			songCount = val
		}
	}

	// Perform combined search
	result, err := h.searcher.Search(ctx, query, artistCount, albumCount, songCount)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("search failed: %w", err))
		return
	}

	// Convert artists to ArtistID3 format
	var artists []response.ArtistID3
	for _, a := range result.Artists {
		artistID3 := response.ArtistID3{
			ID:         h.idTranslator.ToExternal(a.ID),
			Name:       a.Name,
			AlbumCount: a.AlbumCount,
		}
		if a.CoverArtPath != "" {
			artistID3.CoverArt = ids.ArtistCoverArtPrefix + h.idTranslator.ToExternal(a.ID)
		}
		artists = append(artists, artistID3)
	}

	// Convert albums to AlbumID3 format
	var albums []response.AlbumID3
	for _, a := range result.Albums {
		albumID3 := response.AlbumID3{
			ID:        h.idTranslator.ToExternal(a.ID),
			Name:      a.Name,
			Artist:    a.Artist,
			ArtistID:  "", // Would need to look up artist ID from artist name
			SongCount: a.SongCount,
			Duration:  a.Duration,
			Year:      a.Year,
			Genre:     a.Genre,
		}
		if a.CoverArtPath != "" {
			albumID3.CoverArt = ids.AlbumCoverArtPrefix + h.idTranslator.ToExternal(a.ID)
		}
		if a.LastScannedAt != nil {
			albumID3.Created = time.Unix(0, *a.LastScannedAt*1e6).Format(time.RFC3339)
		}
		albums = append(albums, albumID3)
	}

	// Convert songs to Child
	var songs []response.Child
	for _, s := range result.Songs {
		songs = append(songs, mediaFileToChild(s, h.idTranslator))
	}

	resp := response.Search3Response{
		BaseResponse: response.NewSuccessResponse(),
		SearchResult3: &response.SearchResult3{
			Artists: artists,
			Albums:  albums,
			Songs:   songs,
		},
	}

	auth.WriteXMLResponse(w, r, resp)
}

// Helper functions

func mediaFileToChild(mf repo.MediaFile, translator *ids.Translator) response.Child {
	child := response.Child{
		ID:          translator.ToExternal(mf.ID),
		Title:       mf.Title,
		IsDir:       mf.MediaType == "directory",
		Album:       mf.Album,
		Artist:      mf.Artist,
		Track:       mf.TrackNumber,
		Year:        mf.Year,
		Genre:       mf.Genre,
		Size:        mf.FileSize,
		Duration:    mf.Duration,
		BitRate:     mf.BitRate,
		DiscNumber:  mf.DiscNumber,
		Path:        mf.Path,
		ContentType: getContentType(mf.Format),
		Suffix:      mf.Format,
		IsVideo:     mf.MediaType == "video",
	}

	if mf.CoverArtPath != "" {
		child.CoverArt = translator.ToExternal(mf.ID)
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
	switch format {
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
