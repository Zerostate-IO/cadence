// Package browse implements the library browsing API endpoints.
// These endpoints provide access to music folders, indexes, directories,
// genres, artists, albums, and songs.
package browse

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

type MediaFolderGetter interface {
	GetAll(ctx context.Context) ([]repo.MediaFolder, error)
	GetByUserID(ctx context.Context, userID string) ([]repo.MediaFolder, error)
}

type GenreGetter interface {
	GetAll(ctx context.Context) ([]repo.Genre, error)
}

type IndexGetter interface {
	GetIndexes(ctx context.Context, folderID *int64) (*repo.Indexes, error)
}

type MediaFileGetter interface {
	GetByID(ctx context.Context, id int64) (*repo.MediaFile, error)
	GetChildren(ctx context.Context, parentPath string) ([]repo.MediaFile, error)
	GetByPath(ctx context.Context, path string) (*repo.MediaFile, error)
	GetByAlbumID(ctx context.Context, albumID int64) ([]repo.MediaFile, error)
	GetByGenre(ctx context.Context, genre string, offset, count int) ([]repo.MediaFile, error)
}

type ArtistGetter interface {
	GetAll(ctx context.Context) ([]repo.Artist, error)
	GetByFolderID(ctx context.Context, folderID int64) ([]repo.Artist, error)
	GetByID(ctx context.Context, id int64) (*repo.Artist, error)
}

type AlbumGetter interface {
	GetByArtistID(ctx context.Context, artistID int64) ([]repo.Album, error)
	GetByID(ctx context.Context, id int64) (*repo.Album, error)
}

// Handler provides browse API handlers.
type Handler struct {
	mediaFolderRepo MediaFolderGetter
	artistRepo      ArtistGetter
	albumRepo       AlbumGetter
	mediaFileRepo   MediaFileGetter
	genreRepo       GenreGetter
	indexRepo       IndexGetter
	idTranslator    *ids.Translator
}

// NewHandler creates a new browse handler.
func NewHandler(
	mediaFolderRepo *repo.MediaFolderRepository,
	artistRepo *repo.ArtistRepository,
	albumRepo *repo.AlbumRepository,
	mediaFileRepo *repo.MediaFileRepository,
	genreRepo *repo.GenreRepository,
	indexRepo *repo.IndexRepository,
	idTranslator *ids.Translator,
) *Handler {
	return &Handler{
		mediaFolderRepo: mediaFolderRepo,
		artistRepo:      artistRepo,
		albumRepo:       albumRepo,
		mediaFileRepo:   mediaFileRepo,
		genreRepo:       genreRepo,
		indexRepo:       indexRepo,
		idTranslator:    idTranslator,
	}
}

// GetMusicFolders returns all configured music folders.
func (h *Handler) GetMusicFolders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := auth.GetUsername(ctx)

	var folders []repo.MediaFolder
	var err error

	if username != "" {
		folders, err = h.mediaFolderRepo.GetByUserID(ctx, username)
	} else {
		folders, err = h.mediaFolderRepo.GetAll(ctx)
	}

	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get music folders: %w", err))
		return
	}

	resp := response.MusicFoldersResponse{
		BaseResponse: response.NewSuccessResponse(),
		MusicFolders: &response.MusicFolders{},
	}

	for _, f := range folders {
		resp.MusicFolders.Folders = append(resp.MusicFolders.Folders, response.MusicFolder{
			ID:   strconv.FormatInt(f.ID, 10),
			Name: f.Name,
		})
	}

	auth.WriteXMLResponse(w, r, resp)
}

// GetIndexes returns the indexed structure of the library.
func (h *Handler) GetIndexes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse optional parameters
	var folderID *int64
	if id := r.URL.Query().Get("musicFolderId"); id != "" {
		translated, err := h.idTranslator.Translate(id)
		if err == nil && translated != "" {
			if fid, err := strconv.ParseInt(translated, 10, 64); err == nil {
				folderID = &fid
			}
		}
	}

	// Get indexes
	indexes, err := h.indexRepo.GetIndexes(ctx, folderID)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get indexes: %w", err))
		return
	}

	resp := response.IndexesResponse{
		BaseResponse: response.NewSuccessResponse(),
		Indexes: &response.Indexes{
			LastModified:    indexes.LastModified,
			IgnoredArticles: indexes.IgnoredArticles,
		},
	}

	for _, idx := range indexes.Indexes {
		index := response.Index{Name: idx.Name}
		for _, a := range idx.Artists {
			index.Artists = append(index.Artists, response.Artist{
				ID:   h.idTranslator.ToExternal(a.ID),
				Name: a.Name,
			})
		}
		resp.Indexes.Index = append(resp.Indexes.Index, index)
	}

	auth.WriteXMLResponse(w, r, resp)
}

// GetMusicDirectory returns the contents of a music directory.
func (h *Handler) GetMusicDirectory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id := r.URL.Query().Get("id")
	if id == "" {
		auth.WriteError(w, r, fmt.Errorf("missing id parameter"))
		return
	}

	// Translate ID
	translated, err := h.idTranslator.Translate(id)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id: %w", err))
		return
	}

	fileID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	// Get the directory
	dir, err := h.mediaFileRepo.GetByID(ctx, fileID)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get directory: %w", err))
		return
	}
	if dir == nil {
		auth.WriteError(w, r, fmt.Errorf("directory not found"))
		return
	}

	// Get children
	children, err := h.mediaFileRepo.GetChildren(ctx, dir.Path)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get children: %w", err))
		return
	}

	resp := response.DirectoryResponse{
		BaseResponse: response.NewSuccessResponse(),
		Directory: &response.Directory{
			ID:     h.idTranslator.ToExternal(dir.ID),
			Name:   dir.Title,
			Parent: getParentID(dir.ParentPath, h.mediaFileRepo, ctx, h.idTranslator),
		},
	}

	for _, child := range children {
		resp.Directory.Children = append(resp.Directory.Children, mediaFileToChild(child, h.idTranslator))
	}

	auth.WriteXMLResponse(w, r, resp)
}

// GetGenres returns all genres in the library.
func (h *Handler) GetGenres(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	genres, err := h.genreRepo.GetAll(ctx)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get genres: %w", err))
		return
	}

	resp := response.GenresResponse{
		BaseResponse: response.NewSuccessResponse(),
		Genres:       &response.Genres{},
	}

	for _, g := range genres {
		resp.Genres.Genre = append(resp.Genres.Genre, response.Genre{
			Content:    g.Name,
			AlbumCount: g.AlbumCount,
			SongCount:  g.SongCount,
		})
	}

	auth.WriteXMLResponse(w, r, resp)
}

// GetArtists returns all artists (ID3 tag based).
func (h *Handler) GetArtists(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse optional musicFolderId
	var folderID *int64
	if id := r.URL.Query().Get("musicFolderId"); id != "" {
		translated, err := h.idTranslator.Translate(id)
		if err == nil && translated != "" {
			if fid, err := strconv.ParseInt(translated, 10, 64); err == nil {
				folderID = &fid
			}
		}
	}

	var artists []repo.Artist
	var err error

	if folderID != nil {
		artists, err = h.artistRepo.GetByFolderID(ctx, *folderID)
	} else {
		artists, err = h.artistRepo.GetAll(ctx)
	}

	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get artists: %w", err))
		return
	}

	resp := response.ArtistsResponse{
		BaseResponse: response.NewSuccessResponse(),
		Artists: &response.ArtistsID3{
			IgnoredArticles: "The El La Los Las Le Les",
		},
	}

	// Group by first letter
	indexMap := make(map[string][]response.ArtistID3)
	var letters []string
	seenLetters := make(map[string]bool)

	for _, a := range artists {
		firstLetter := getFirstLetter(a.Name)
		if !seenLetters[firstLetter] {
			letters = append(letters, firstLetter)
			seenLetters[firstLetter] = true
		}

		artistID3 := response.ArtistID3{
			ID:         h.idTranslator.ToExternal(a.ID),
			Name:       a.Name,
			AlbumCount: a.AlbumCount,
		}
		if a.CoverArtPath != "" {
			artistID3.CoverArt = ids.ArtistCoverArtPrefix + h.idTranslator.ToExternal(a.ID)
		}
		indexMap[firstLetter] = append(indexMap[firstLetter], artistID3)
	}

	for _, letter := range letters {
		resp.Artists.Index = append(resp.Artists.Index, response.IndexID3{
			Name:    letter,
			Artists: indexMap[letter],
		})
	}

	auth.WriteXMLResponse(w, r, resp)
}

// GetArtist returns a single artist with albums.
func (h *Handler) GetArtist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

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

	artistID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	artist, err := h.artistRepo.GetByID(ctx, artistID)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get artist: %w", err))
		return
	}
	if artist == nil {
		auth.WriteError(w, r, fmt.Errorf("artist not found"))
		return
	}

	albums, err := h.albumRepo.GetByArtistID(ctx, artistID)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get albums: %w", err))
		return
	}

	resp := response.ArtistResponse{
		BaseResponse: response.NewSuccessResponse(),
		Artist: &response.ArtistWithAlbumsID3{
			ArtistID3: response.ArtistID3{
				ID:         h.idTranslator.ToExternal(artist.ID),
				Name:       artist.Name,
				AlbumCount: artist.AlbumCount,
			},
		},
	}

	if artist.CoverArtPath != "" {
		resp.Artist.CoverArt = ids.ArtistCoverArtPrefix + h.idTranslator.ToExternal(artist.ID)
	}

	for _, album := range albums {
		albumID3 := response.AlbumID3{
			ID:        h.idTranslator.ToExternal(album.ID),
			Name:      album.Name,
			Artist:    album.Artist,
			ArtistID:  "", // Would need to look up artist ID from artist name
			SongCount: album.SongCount,
			Duration:  album.Duration,
			Year:      album.Year,
			Genre:     album.Genre,
		}
		if album.CoverArtPath != "" {
			albumID3.CoverArt = ids.AlbumCoverArtPrefix + h.idTranslator.ToExternal(album.ID)
		}
		if album.LastScannedAt != nil {
			albumID3.Created = time.Unix(0, *album.LastScannedAt*1e6).Format(time.RFC3339)
		}
		resp.Artist.Albums = append(resp.Artist.Albums, albumID3)
	}

	auth.WriteXMLResponse(w, r, resp)
}

// GetAlbum returns a single album with songs.
func (h *Handler) GetAlbum(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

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

	albumID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	album, err := h.albumRepo.GetByID(ctx, albumID)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get album: %w", err))
		return
	}
	if album == nil {
		auth.WriteError(w, r, fmt.Errorf("album not found"))
		return
	}

	songs, err := h.mediaFileRepo.GetByAlbumID(ctx, albumID)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get songs: %w", err))
		return
	}

	resp := response.AlbumResponse{
		BaseResponse: response.NewSuccessResponse(),
		Album: &response.AlbumWithSongsID3{
			AlbumID3: response.AlbumID3{
				ID:        h.idTranslator.ToExternal(album.ID),
				Name:      album.Name,
				Artist:    album.Artist,
				SongCount: album.SongCount,
				Duration:  album.Duration,
				Year:      album.Year,
				Genre:     album.Genre,
			},
		},
	}

	if album.CoverArtPath != "" {
		resp.Album.CoverArt = ids.AlbumCoverArtPrefix + h.idTranslator.ToExternal(album.ID)
	}
	if album.LastScannedAt != nil {
		resp.Album.Created = time.Unix(0, *album.LastScannedAt*1e6).Format(time.RFC3339)
	}

	for _, song := range songs {
		resp.Album.Songs = append(resp.Album.Songs, mediaFileToChild(song, h.idTranslator))
	}

	auth.WriteXMLResponse(w, r, resp)
}

// GetSong returns a single song.
func (h *Handler) GetSong(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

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

	songID, err := strconv.ParseInt(translated, 10, 64)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("invalid id format: %w", err))
		return
	}

	song, err := h.mediaFileRepo.GetByID(ctx, songID)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get song: %w", err))
		return
	}
	if song == nil {
		auth.WriteError(w, r, fmt.Errorf("song not found"))
		return
	}

	child := mediaFileToChild(*song, h.idTranslator)
	resp := response.SongResponse{
		BaseResponse: response.NewSuccessResponse(),
		Song:         &child,
	}

	auth.WriteXMLResponse(w, r, resp)
}

// GetSongsByGenre returns songs filtered by genre.
func (h *Handler) GetSongsByGenre(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	genre := r.URL.Query().Get("genre")
	if genre == "" {
		auth.WriteError(w, r, fmt.Errorf("missing genre parameter"))
		return
	}

	offset := 0
	if o := r.URL.Query().Get("offset"); o != "" {
		if val, err := strconv.Atoi(o); err == nil {
			offset = val
		}
	}

	count := 10
	if c := r.URL.Query().Get("count"); c != "" {
		if val, err := strconv.Atoi(c); err == nil && val > 0 {
			count = val
		}
	}

	songs, err := h.mediaFileRepo.GetByGenre(ctx, genre, offset, count)
	if err != nil {
		auth.WriteError(w, r, fmt.Errorf("failed to get songs by genre: %w", err))
		return
	}

	resp := struct {
		response.BaseResponse
		SongsByGenre *response.Genres `xml:"songsByGenre"`
	}{
		BaseResponse: response.NewSuccessResponse(),
		SongsByGenre: &response.Genres{},
	}

	// Note: The actual response should have songs, not genres
	// This is a simplified implementation
	for _, song := range songs {
		_ = song // Placeholder - would need proper song list type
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

	if mf.ParentPath != "" {
		// Would need to look up parent ID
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

func getParentID(parentPath string, repo MediaFileGetter, ctx context.Context, translator *ids.Translator) string {
	if parentPath == "" {
		return ""
	}
	parent, err := repo.GetByPath(ctx, parentPath)
	if err != nil || parent == nil {
		return ""
	}
	return translator.ToExternal(parent.ID)
}

func getFirstLetter(name string) string {
	if len(name) == 0 {
		return "#"
	}
	// Strip ignored articles
	articles := []string{"The ", "El ", "La ", "Los ", "Las ", "Le ", "Les "}
	stripped := name
	for _, article := range articles {
		if len(stripped) > len(article) && stripped[:len(article)] == article {
			stripped = stripped[len(article):]
			break
		}
	}
	if len(stripped) == 0 {
		return "#"
	}
	letter := string(stripped[0])
	if letter < "A" || letter > "Z" && letter < "a" || letter > "z" {
		return "#"
	}
	if letter >= "a" && letter <= "z" {
		letter = string(letter[0] - 32)
	}
	return letter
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
