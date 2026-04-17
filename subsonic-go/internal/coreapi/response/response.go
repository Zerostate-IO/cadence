// Package response provides Subsonic API response types for XML/JSON serialization.
//
// These types map to the Subsonic REST API XSD schema at subsonic-rest-api.xsd.
// All types are designed to be serialized to XML (default) or JSON based on
// the client's format request parameter.
package response

import (
	"encoding/xml"
)

const (
	// XMLNS is the Subsonic REST API namespace.
	XMLNS = "http://subsonic.org/restapi"
	// APIVersion is the supported Subsonic API version.
	APIVersion = "1.13.0"
)

// BaseResponse is the root XML response element for all Subsonic API responses.
type BaseResponse struct {
	XMLName xml.Name `xml:"subsonic-response"`
	Xmlns   string   `xml:"xmlns,attr"`
	Status  string   `xml:"status,attr"`
	Version string   `xml:"version,attr"`
}

// NewSuccessResponse creates a new successful response.
func NewSuccessResponse() BaseResponse {
	return BaseResponse{
		Xmlns:   XMLNS,
		Status:  "ok",
		Version: APIVersion,
	}
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	BaseResponse
	Error *Error `xml:"error,omitempty"`
}

// Error represents an error element in Subsonic API responses.
type Error struct {
	Code    int    `xml:"code,attr"`
	Message string `xml:"message,attr"`
}

// NewErrorResponse creates a new error response.
func NewErrorResponse(code int, message string) ErrorResponse {
	return ErrorResponse{
		BaseResponse: BaseResponse{
			Xmlns:   XMLNS,
			Status:  "failed",
			Version: APIVersion,
		},
		Error: &Error{
			Code:    code,
			Message: message,
		},
	}
}

// LicenseResponse represents a getLicense response.
type LicenseResponse struct {
	BaseResponse
	License *License `xml:"license"`
}

// License represents license information.
type License struct {
	Email          string `xml:"email,attr"`
	Valid          bool   `xml:"valid,attr"`
	LicenseExpires string `xml:"licenseExpires,attr,omitempty"`
	TrialExpires   string `xml:"trialExpires,attr,omitempty"`
}

// MusicFoldersResponse represents a getMusicFolders response.
type MusicFoldersResponse struct {
	BaseResponse
	MusicFolders *MusicFolders `xml:"musicFolders"`
}

// MusicFolders contains a list of music folders.
type MusicFolders struct {
	Folders []MusicFolder `xml:"musicFolder"`
}

// MusicFolder represents a music folder.
type MusicFolder struct {
	ID   string `xml:"id,attr"`
	Name string `xml:"name,attr"`
}

// IndexesResponse represents a getIndexes response.
type IndexesResponse struct {
	BaseResponse
	Indexes *Indexes `xml:"indexes"`
}

// Indexes contains the indexed structure of the library.
type Indexes struct {
	LastModified    int64    `xml:"lastModified,attr"`
	IgnoredArticles string   `xml:"ignoredArticles,attr"`
	Shortcuts       []Artist `xml:"shortcut,omitempty"`
	Index           []Index  `xml:"index"`
	Children        []Child  `xml:"child,omitempty"`
}

// Index represents a letter-indexed group of artists.
type Index struct {
	Name    string   `xml:"name,attr"`
	Artists []Artist `xml:"artist"`
}

// Artist represents an artist in index/directory responses (legacy format).
type Artist struct {
	ID            string `xml:"id,attr"`
	Name          string `xml:"name,attr"`
	Starred       string `xml:"starred,attr,omitempty"`
	AverageRating string `xml:"averageRating,attr,omitempty"`
	UserRating    int    `xml:"userRating,attr,omitempty"`
}

// ArtistsResponse represents a getArtists response (ID3 tags).
type ArtistsResponse struct {
	BaseResponse
	Artists *ArtistsID3 `xml:"artists"`
}

// ArtistsID3 contains the ID3-tag based artist index.
type ArtistsID3 struct {
	IgnoredArticles string     `xml:"ignoredArticles,attr"`
	Index           []IndexID3 `xml:"index"`
}

// IndexID3 represents a letter-indexed group of artists (ID3 format).
type IndexID3 struct {
	Name    string      `xml:"name,attr"`
	Artists []ArtistID3 `xml:"artist"`
}

// ArtistID3 represents an artist with ID3 tag information.
type ArtistID3 struct {
	ID         string `xml:"id,attr"`
	Name       string `xml:"name,attr"`
	CoverArt   string `xml:"coverArt,attr,omitempty"`
	AlbumCount int    `xml:"albumCount,attr,omitempty"`
	Starred    string `xml:"starred,attr,omitempty"`
}

// ArtistResponse represents a getArtist response.
type ArtistResponse struct {
	BaseResponse
	Artist *ArtistWithAlbumsID3 `xml:"artist"`
}

// ArtistWithAlbumsID3 represents an artist with albums.
type ArtistWithAlbumsID3 struct {
	ArtistID3
	Albums []AlbumID3 `xml:"album"`
}

// AlbumID3 represents an album with ID3 tag information.
type AlbumID3 struct {
	ID        string `xml:"id,attr"`
	Name      string `xml:"name,attr"`
	Artist    string `xml:"artist,attr,omitempty"`
	ArtistID  string `xml:"artistId,attr,omitempty"`
	CoverArt  string `xml:"coverArt,attr,omitempty"`
	SongCount int    `xml:"songCount,attr,omitempty"`
	Duration  int    `xml:"duration,attr,omitempty"`
	Created   string `xml:"created,attr,omitempty"`
	Starred   string `xml:"starred,attr,omitempty"`
	Year      int    `xml:"year,attr,omitempty"`
	Genre     string `xml:"genre,attr,omitempty"`
}

// AlbumResponse represents a getAlbum response.
type AlbumResponse struct {
	BaseResponse
	Album *AlbumWithSongsID3 `xml:"album"`
}

// AlbumWithSongsID3 represents an album with songs.
type AlbumWithSongsID3 struct {
	AlbumID3
	Songs []Child `xml:"song"`
}

// SongResponse represents a getSong response.
type SongResponse struct {
	BaseResponse
	Song *Child `xml:"song"`
}

// DirectoryResponse represents a getMusicDirectory response.
type DirectoryResponse struct {
	BaseResponse
	Directory *Directory `xml:"directory"`
}

// Directory represents a music directory.
type Directory struct {
	ID            string  `xml:"id,attr"`
	Parent        string  `xml:"parent,attr,omitempty"`
	Name          string  `xml:"name,attr"`
	Starred       string  `xml:"starred,attr,omitempty"`
	Children      []Child `xml:"child"`
	AverageRating string  `xml:"averageRating,attr,omitempty"`
	UserRating    int     `xml:"userRating,attr,omitempty"`
}

// Child represents a file or directory in Subsonic responses.
type Child struct {
	ID                    string `xml:"id,attr"`
	Parent                string `xml:"parent,attr,omitempty"`
	IsDir                 bool   `xml:"isDir,attr"`
	Title                 string `xml:"title,attr"`
	Album                 string `xml:"album,attr,omitempty"`
	Artist                string `xml:"artist,attr,omitempty"`
	Track                 int    `xml:"track,attr,omitempty"`
	Year                  int    `xml:"year,attr,omitempty"`
	Genre                 string `xml:"genre,attr,omitempty"`
	CoverArt              string `xml:"coverArt,attr,omitempty"`
	Size                  int64  `xml:"size,attr,omitempty"`
	ContentType           string `xml:"contentType,attr,omitempty"`
	Suffix                string `xml:"suffix,attr,omitempty"`
	TranscodedContentType string `xml:"transcodedContentType,attr,omitempty"`
	TranscodedSuffix      string `xml:"transcodedSuffix,attr,omitempty"`
	Path                  string `xml:"path,attr,omitempty"`
	Duration              int    `xml:"duration,attr,omitempty"`
	BitRate               int    `xml:"bitRate,attr,omitempty"`
	DiscNumber            int    `xml:"discNumber,attr,omitempty"`
	Created               string `xml:"created,attr,omitempty"`
	Starred               string `xml:"starred,attr,omitempty"`
	IsVideo               bool   `xml:"isVideo,attr,omitempty"`
	AlbumID               string `xml:"albumId,attr,omitempty"`
	ArtistID              string `xml:"artistId,attr,omitempty"`
	Type                  string `xml:"type,attr,omitempty"`
	UserRating            int    `xml:"userRating,attr,omitempty"`
	AverageRating         string `xml:"averageRating,attr,omitempty"`
	BookmarkPosition      int64  `xml:"bookmarkPosition,attr,omitempty"`
	OriginalWidth         int    `xml:"originalWidth,attr,omitempty"`
	OriginalHeight        int    `xml:"originalHeight,attr,omitempty"`
}

// GenresResponse represents a getGenres response.
type GenresResponse struct {
	BaseResponse
	Genres *Genres `xml:"genres"`
}

// Genres contains a list of genres.
type Genres struct {
	Genre []Genre `xml:"genre"`
}

// Genre represents a music genre.
type Genre struct {
	Content    string `xml:",chardata"`
	AlbumCount int    `xml:"albumCount,attr"`
	SongCount  int    `xml:"songCount,attr"`
}

// SearchResponse represents a search (deprecated) response.
type SearchResponse struct {
	BaseResponse
	SearchResult *SearchResult `xml:"searchResult"`
}

// SearchResult represents search results (deprecated search endpoint).
type SearchResult struct {
	Offset    int     `xml:"offset,attr"`
	TotalHits int     `xml:"totalHits,attr"`
	Matches   []Child `xml:"match"`
}

// Search2Response represents a search2 response.
type Search2Response struct {
	BaseResponse
	SearchResult2 *SearchResult2 `xml:"searchResult2"`
}

// SearchResult2 represents search2 results.
// Albums and songs are returned as a single list of children,
// distinguished by isDir attribute (albums: isDir=true, songs: isDir=false).
type SearchResult2 struct {
	Artists  []Artist `xml:"artist,omitempty"`
	Children []Child  `xml:"child,omitempty"`
}

// Search3Response represents a search3 response.
type Search3Response struct {
	BaseResponse
	SearchResult3 *SearchResult3 `xml:"searchResult3"`
}

// SearchResult3 represents search3 results.
type SearchResult3 struct {
	Artists []ArtistID3 `xml:"artist,omitempty"`
	Albums  []AlbumID3  `xml:"album,omitempty"`
	Songs   []Child     `xml:"song,omitempty"`
}

// PlaylistsResponse represents a getPlaylists response.
type PlaylistsResponse struct {
	BaseResponse
	Playlists *Playlists `xml:"playlists"`
}

// Playlists contains a list of playlists.
type Playlists struct {
	Playlists []Playlist `xml:"playlist"`
}

// Playlist represents a playlist summary.
type Playlist struct {
	ID        string `xml:"id,attr"`
	Name      string `xml:"name,attr"`
	Owner     string `xml:"owner,attr,omitempty"`
	Comment   string `xml:"comment,attr,omitempty"`
	SongCount int    `xml:"songCount,attr,omitempty"`
	Created   string `xml:"created,attr,omitempty"`
	Changed   string `xml:"changed,attr,omitempty"`
	Duration  int    `xml:"duration,attr,omitempty"`
	Public    bool   `xml:"public,attr,omitempty"`
}

// PlaylistResponse represents a getPlaylist response.
type PlaylistResponse struct {
	BaseResponse
	Playlist *PlaylistWithSongs `xml:"playlist"`
}

// PlaylistWithSongs represents a playlist with songs.
type PlaylistWithSongs struct {
	Playlist
	Entries []Child `xml:"entry"`
}

// BookmarksResponse represents a getBookmarks response.
type BookmarksResponse struct {
	BaseResponse
	Bookmarks *Bookmarks `xml:"bookmarks"`
}

// Bookmarks contains a list of bookmarks.
type Bookmarks struct {
	Bookmarks []Bookmark `xml:"bookmark"`
}

// Bookmark represents a single bookmark.
type Bookmark struct {
	Position int64  `xml:"position,attr"`
	Username string `xml:"username,attr"`
	Comment  string `xml:"comment,attr,omitempty"`
	Created  string `xml:"created,attr"`
	Changed  string `xml:"changed,attr"`
	Entry    *Child `xml:"entry"`
}

// PlayQueueResponse represents a getPlayQueue response.
type PlayQueueResponse struct {
	BaseResponse
	PlayQueue *PlayQueue `xml:"playQueue,omitempty"`
}

// PlayQueue represents a saved play queue.
type PlayQueue struct {
	Username  string  `xml:"username,attr,omitempty"`
	Current   string  `xml:"current,attr,omitempty"`
	Position  int64   `xml:"position,attr,omitempty"`
	Changed   string  `xml:"changed,attr,omitempty"`
	ChangedBy string  `xml:"changedBy,attr,omitempty"`
	Entries   []Child `xml:"entry,omitempty"`
}

// SharesResponse represents a getShares response.
type SharesResponse struct {
	BaseResponse
	Shares *Shares `xml:"shares"`
}

// Shares contains a list of shares.
type Shares struct {
	Shares []Share `xml:"share"`
}

// Share represents a single share.
type Share struct {
	ID          string  `xml:"id,attr"`
	URL         string  `xml:"url,attr"`
	Username    string  `xml:"username,attr"`
	Created     string  `xml:"created,attr,omitempty"`
	Expires     string  `xml:"expires,attr,omitempty"`
	LastVisited string  `xml:"lastVisited,attr,omitempty"`
	VisitCount  int     `xml:"visitCount,attr,omitempty"`
	Description string  `xml:"description,attr,omitempty"`
	Entries     []Child `xml:"entry,omitempty"`
}

// UserResponse represents a getUser response.
type UserResponse struct {
	BaseResponse
	User *User `xml:"user"`
}

// UsersResponse represents a getUsers response.
type UsersResponse struct {
	BaseResponse
	Users *Users `xml:"users"`
}

// Users contains a list of users.
type Users struct {
	Users []User `xml:"user"`
}

// User represents a user in responses.
type User struct {
	Username          string  `xml:"username,attr"`
	Email             string  `xml:"email,attr,omitempty"`
	AdminRole         bool    `xml:"adminRole,attr,omitempty"`
	SettingsRole      bool    `xml:"settingsRole,attr,omitempty"`
	StreamRole        bool    `xml:"streamRole,attr,omitempty"`
	DownloadRole      bool    `xml:"downloadRole,attr,omitempty"`
	UploadRole        bool    `xml:"uploadRole,attr,omitempty"`
	ShareRole         bool    `xml:"shareRole,attr,omitempty"`
	JukeboxRole       bool    `xml:"jukeboxRole,attr,omitempty"`
	PodcastRole       bool    `xml:"podcastRole,attr,omitempty"`
	CoverArtRole      bool    `xml:"coverArtRole,attr,omitempty"`
	CommentRole       bool    `xml:"commentRole,attr,omitempty"`
	ScrobblingEnabled bool    `xml:"scrobblingEnabled,attr,omitempty"`
	MaxBitRate        int     `xml:"maxBitRate,attr,omitempty"`
	Folder            []int64 `xml:"folder,omitempty"`
}

// PodcastsResponse represents a getPodcasts response.
type PodcastsResponse struct {
	BaseResponse
	Podcasts *Podcasts `xml:"podcasts"`
}

// Podcasts contains a list of podcast channels.
type Podcasts struct {
	Channels []PodcastChannel `xml:"channel"`
}

// PodcastChannel represents a podcast channel/feed.
type PodcastChannel struct {
	ID               string           `xml:"id,attr"`
	URL              string           `xml:"url,attr"`
	Title            string           `xml:"title,attr"`
	Description      string           `xml:"description,attr,omitempty"`
	CoverArt         string           `xml:"coverArt,attr,omitempty"`
	OriginalImageURL string           `xml:"originalImageUrl,attr,omitempty"`
	Status           string           `xml:"status,attr"`
	Episodes         []PodcastEpisode `xml:"episode"`
}

// PodcastEpisode represents a single podcast episode.
type PodcastEpisode struct {
	ID          string `xml:"id,attr"`
	StreamID    string `xml:"streamId,attr"`
	ChannelID   string `xml:"channelId,attr"`
	Title       string `xml:"title,attr"`
	Description string `xml:"description,attr,omitempty"`
	PublishDate string `xml:"publishDate,attr,omitempty"`
	Status      string `xml:"status,attr"`
	Parent      string `xml:"parent,attr,omitempty"`
	IsDir       bool   `xml:"isDir,attr"`
	Year        int    `xml:"year,attr,omitempty"`
	Genre       string `xml:"genre,attr,omitempty"`
	CoverArt    string `xml:"coverArt,attr,omitempty"`
	Size        int64  `xml:"size,attr,omitempty"`
	ContentType string `xml:"contentType,attr,omitempty"`
	Suffix      string `xml:"suffix,attr,omitempty"`
	Duration    int    `xml:"duration,attr,omitempty"`
	BitRate     int    `xml:"bitRate,attr,omitempty"`
	Path        string `xml:"path,attr,omitempty"`
	PlayCount   int    `xml:"playCount,attr,omitempty"`
}

// NewestPodcastsResponse represents a getNewestPodcasts response.
type NewestPodcastsResponse struct {
	BaseResponse
	NewestPodcasts *NewestPodcasts `xml:"newestPodcasts"`
}

// NewestPodcasts contains a list of recent podcast episodes.
type NewestPodcasts struct {
	Episodes []PodcastEpisode `xml:"episode"`
}

// InternetRadioStationsResponse represents a getInternetRadioStations response.
type InternetRadioStationsResponse struct {
	BaseResponse
	InternetRadioStations *InternetRadioStations `xml:"internetRadioStations"`
}

// InternetRadioStations contains a list of radio stations.
type InternetRadioStations struct {
	Stations []InternetRadioStation `xml:"internetRadioStation"`
}

// InternetRadioStation represents a single internet radio station.
type InternetRadioStation struct {
	ID          string `xml:"id,attr"`
	Name        string `xml:"name,attr"`
	StreamURL   string `xml:"streamUrl,attr"`
	HomepageURL string `xml:"homepageUrl,attr,omitempty"`
}

// LyricsResponse represents a getLyrics response.
type LyricsResponse struct {
	BaseResponse
	Lyrics *Lyrics `xml:"lyrics"`
}

// Lyrics represents song lyrics.
type Lyrics struct {
	Artist string `xml:"artist,omitempty"`
	Title  string `xml:"title,omitempty"`
	Value  string `xml:",chardata"`
}

// AudiobookSeriesResponse represents a getAudiobookSeries response.
type AudiobookSeriesResponse struct {
	BaseResponse
	Series *AudiobookSeriesList `xml:"audiobookSeriesList"`
}

// AudiobookSeriesList contains a list of audiobook series.
type AudiobookSeriesList struct {
	Series []AudiobookSeriesEntry `xml:"audiobookSeries"`
}

// AudiobookSeriesEntry represents a single audiobook series.
type AudiobookSeriesEntry struct {
	ID          string `xml:"id,attr"`
	Name        string `xml:"name,attr"`
	BookCount   int    `xml:"bookCount,attr,omitempty"`
	Description string `xml:"description,attr,omitempty"`
}

// AudiobooksResponse represents a getAudiobooks response.
type AudiobooksResponse struct {
	BaseResponse
	Audiobooks *AudiobookList `xml:"audiobooks"`
}

// AudiobookList contains a list of audiobooks.
type AudiobookList struct {
	Books []AudiobookEntry `xml:"audiobook"`
}

// AudiobookEntry represents a single audiobook in browse responses.
type AudiobookEntry struct {
	ID             string `xml:"id,attr"`
	Title          string `xml:"title,attr"`
	Author         string `xml:"author,attr,omitempty"`
	Narrator       string `xml:"narrator,attr,omitempty"`
	SeriesID       string `xml:"seriesId,attr,omitempty"`
	SeriesName     string `xml:"seriesName,attr,omitempty"`
	SeriesPosition string `xml:"seriesPosition,attr,omitempty"`
	CoverArt       string `xml:"coverArt,attr,omitempty"`
	Duration       int    `xml:"duration,attr,omitempty"`
	ChapterCount   int    `xml:"chapterCount,attr,omitempty"`
	Year           int    `xml:"year,attr,omitempty"`
	Genre          string `xml:"genre,attr,omitempty"`
}

// AudiobookResponse represents a getAudiobook response with chapters.
type AudiobookResponse struct {
	BaseResponse
	Audiobook *AudiobookDetail `xml:"audiobook"`
}

// AudiobookDetail represents a full audiobook with chapters.
type AudiobookDetail struct {
	AudiobookEntry
	Chapters []AudiobookChapterEntry `xml:"chapter,omitempty"`
}

// AudiobookChapterEntry represents a single chapter in an audiobook.
type AudiobookChapterEntry struct {
	ID            string `xml:"id,attr"`
	ChapterNumber int    `xml:"chapterNumber,attr"`
	Title         string `xml:"title,attr,omitempty"`
	Duration      int64  `xml:"duration,attr,omitempty"`
}

// AudiobookProgressResponse represents a getAudiobookProgress response.
type AudiobookProgressResponse struct {
	BaseResponse
	Progress *AudiobookProgressEntry `xml:"audiobookProgress,omitempty"`
}

// AudiobookProgressListResponse represents a getAllAudiobookProgress response.
type AudiobookProgressListResponse struct {
	BaseResponse
	ProgressList *AudiobookProgressList `xml:"audiobookProgressList"`
}

// AudiobookProgressList contains a list of audiobook progress entries.
type AudiobookProgressList struct {
	Entries []AudiobookProgressEntry `xml:"audiobookProgress"`
}

// AudiobookProgressEntry represents a user's progress on an audiobook.
type AudiobookProgressEntry struct {
	AudiobookID    string `xml:"audiobookId,attr"`
	CurrentChapter string `xml:"currentChapterId,attr,omitempty"`
	Position       int64  `xml:"position,attr,omitempty"`
	IsFinished     bool   `xml:"isFinished,attr,omitempty"`
	LastPlayedAt   string `xml:"lastPlayedAt,attr,omitempty"`
}
