// Package main provides a fixture capture tool for generating golden fixtures
// from the Java Subsonic reference implementation.
//
// Usage:
//
//	go run ./tools/capture-fixtures [flags]
//
// Flags:
//
//	-server URL     Java reference server URL (default: http://localhost:4040)
//	-user USERNAME  Username for authentication (default: admin)
//	-pass PASSWORD  Password for authentication (default: admin)
//	-output DIR     Output directory for fixtures (default: testdata/contract/rest)
//	-endpoint NAME  Capture specific endpoint only (optional, captures all if not specified)
//	-format json    Output format: xml or json (default: xml)
//
// The tool captures responses from the Java server and saves them as normalized
// XML fixtures that can be used for contract testing against the Go implementation.
package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

// Configuration defaults
const (
	defaultServer  = "http://localhost:4040"
	defaultUser    = "admin"
	defaultPass    = "admin"
	defaultOutput  = "testdata/contract/rest"
	defaultFormat  = "xml"
	apiVersion     = "1.13.0"
	apiClient      = "fixture-capture"
	requestTimeout = 30 * time.Second
)

// EndpointDefinition describes a REST endpoint and its parameters
type EndpointDefinition struct {
	Name        string
	Method      string // GET or POST
	Description string
	Params      map[string]string
	Auth        bool
}

// SubsonicResponse represents the XML response structure
type SubsonicResponse struct {
	XMLName      xml.Name             `xml:"http://subsonic.org/restapi subsonic-response"`
	Status       string               `xml:"status,attr"`
	Version      string               `xml:"version,attr"`
	Error        *ErrorElement        `xml:"error,omitempty"`
	MusicFolders *MusicFoldersElement `xml:"musicFolders,omitempty"`
	Indexes      *IndexesElement      `xml:"indexes,omitempty"`
	Directory    *DirectoryElement    `xml:"directory,omitempty"`
	Genres       *GenresElement       `xml:"genres,omitempty"`
	License      *LicenseElement      `xml:"license,omitempty"`
}

// ErrorElement represents an error in the response
type ErrorElement struct {
	Code    int    `xml:"code,attr"`
	Message string `xml:"message,attr,omitempty"`
}

// MusicFoldersElement represents music folders
type MusicFoldersElement struct {
	MusicFolder []MusicFolderElement `xml:"musicFolder"`
}

// MusicFolderElement represents a single music folder
type MusicFolderElement struct {
	ID   int    `xml:"id,attr"`
	Name string `xml:"name,attr,omitempty"`
}

// IndexesElement represents the index structure
type IndexesElement struct {
	LastModified    int64          `xml:"lastModified,attr"`
	IgnoredArticles string         `xml:"ignoredArticles,attr"`
	Index           []IndexElement `xml:"index"`
}

// IndexElement represents a letter index
type IndexElement struct {
	Name   string          `xml:"name,attr"`
	Artist []ArtistElement `xml:"artist"`
}

// ArtistElement represents an artist in the index
type ArtistElement struct {
	ID            string `xml:"id,attr"`
	Name          string `xml:"name,attr"`
	Starred       string `xml:"starred,attr,omitempty"`
	UserRating    int    `xml:"userRating,attr,omitempty"`
	AverageRating string `xml:"averageRating,attr,omitempty"`
}

// DirectoryElement represents a directory
type DirectoryElement struct {
	ID            string         `xml:"id,attr"`
	Parent        string         `xml:"parent,attr,omitempty"`
	Name          string         `xml:"name,attr"`
	Starred       string         `xml:"starred,attr,omitempty"`
	UserRating    int            `xml:"userRating,attr,omitempty"`
	AverageRating string         `xml:"averageRating,attr,omitempty"`
	Child         []ChildElement `xml:"child"`
}

// ChildElement represents a child item (song, video, directory)
type ChildElement struct {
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
	Duration              int    `xml:"duration,attr,omitempty"`
	BitRate               int    `xml:"bitRate,attr,omitempty"`
	Path                  string `xml:"path,attr,omitempty"`
	IsVideo               bool   `xml:"isVideo,attr,omitempty"`
	UserRating            int    `xml:"userRating,attr,omitempty"`
	AverageRating         string `xml:"averageRating,attr,omitempty"`
	DiscNumber            int    `xml:"discNumber,attr,omitempty"`
	Created               string `xml:"created,attr,omitempty"`
	Starred               string `xml:"starred,attr,omitempty"`
	AlbumID               string `xml:"albumId,attr,omitempty"`
	ArtistID              string `xml:"artistId,attr,omitempty"`
	Type                  string `xml:"type,attr,omitempty"`
	BookmarkPosition      int64  `xml:"bookmarkPosition,attr,omitempty"`
	OriginalWidth         int    `xml:"originalWidth,attr,omitempty"`
	OriginalHeight        int    `xml:"originalHeight,attr,omitempty"`
}

// GenresElement represents genre list
type GenresElement struct {
	Genre []GenreElement `xml:"genre"`
}

// GenreElement represents a genre
type GenreElement struct {
	SongCount  int    `xml:"songCount,attr"`
	AlbumCount int    `xml:"albumCount,attr"`
	Value      string `xml:",chardata"`
}

// LicenseElement represents license info
type LicenseElement struct {
	Valid          bool   `xml:"valid,attr"`
	Email          string `xml:"email,attr,omitempty"`
	LicenseExpires string `xml:"licenseExpires,attr,omitempty"`
	TrialExpires   string `xml:"trialExpires,attr,omitempty"`
}

// In-scope endpoints organized by classification
// v1-core: 50 endpoints, v1-late-wave: 17 endpoints
var inScopeEndpoints = []EndpointDefinition{
	// Section 1: System and License (v1-core)
	{Name: "ping", Method: "GET", Description: "Health check", Params: nil, Auth: false},
	{Name: "getLicense", Method: "GET", Description: "License info", Params: nil, Auth: true},

	// Section 2: Library Browsing (v1-core)
	{Name: "getMusicFolders", Method: "GET", Description: "Music folder listing", Params: nil, Auth: true},
	{Name: "getIndexes", Method: "GET", Description: "Artist/album index (legacy)", Params: nil, Auth: true},
	{Name: "getMusicDirectory", Method: "GET", Description: "Directory contents", Params: map[string]string{"id": "0"}, Auth: true},
	{Name: "getGenres", Method: "GET", Description: "Genre listing", Params: nil, Auth: true},
	{Name: "getSongsByGenre", Method: "GET", Description: "Songs by genre", Params: map[string]string{"genre": "Rock"}, Auth: true},
	{Name: "getArtists", Method: "GET", Description: "ID3 artist index", Params: nil, Auth: true},
	{Name: "getArtist", Method: "GET", Description: "ID3 artist details", Params: map[string]string{"id": "1"}, Auth: true},
	{Name: "getAlbum", Method: "GET", Description: "ID3 album details", Params: map[string]string{"id": "1"}, Auth: true},
	{Name: "getSong", Method: "GET", Description: "Single song metadata", Params: map[string]string{"id": "1"}, Auth: true},

	// Section 3: Search (v1-core)
	{Name: "search", Method: "GET", Description: "Legacy search", Params: map[string]string{"query": "test"}, Auth: true},
	{Name: "search2", Method: "GET", Description: "Structured search", Params: map[string]string{"query": "test"}, Auth: true},
	{Name: "search3", Method: "GET", Description: "ID3 search", Params: map[string]string{"query": "test"}, Auth: true},

	// Section 4: Album Lists (v1-core)
	{Name: "getAlbumList", Method: "GET", Description: "Legacy album list", Params: map[string]string{"type": "newest"}, Auth: true},
	{Name: "getAlbumList2", Method: "GET", Description: "ID3 album list", Params: map[string]string{"type": "newest"}, Auth: true},
	{Name: "getRandomSongs", Method: "GET", Description: "Random songs", Params: nil, Auth: true},
	{Name: "getVideos", Method: "GET", Description: "Video library", Params: nil, Auth: true},

	// Section 5: Now Playing and Scrobbling (v1-core)
	{Name: "getNowPlaying", Method: "GET", Description: "Current play status", Params: nil, Auth: true},
	{Name: "scrobble", Method: "GET", Description: "Submit play status", Params: map[string]string{"id": "1", "submission": "false"}, Auth: true},

	// Section 6: Streaming (v1-core) - captures response metadata only
	{Name: "getCoverArt", Method: "GET", Description: "Cover art images", Params: map[string]string{"id": "1"}, Auth: true},
	{Name: "getAvatar", Method: "GET", Description: "User avatar", Params: map[string]string{"username": "admin"}, Auth: true},

	// Section 7: Playlists (v1-core)
	{Name: "getPlaylists", Method: "GET", Description: "List playlists", Params: nil, Auth: true},
	{Name: "getPlaylist", Method: "GET", Description: "Playlist with songs", Params: map[string]string{"id": "1"}, Auth: true},
	{Name: "createPlaylist", Method: "GET", Description: "Create playlist", Params: map[string]string{"name": "test-playlist"}, Auth: true},

	// Section 8: Play Queue (v1-core)
	{Name: "getPlayQueue", Method: "GET", Description: "Saved play queue", Params: nil, Auth: true},

	// Section 9: Starred/Rating (v1-core)
	{Name: "getStarred", Method: "GET", Description: "Starred items (legacy)", Params: nil, Auth: true},
	{Name: "getStarred2", Method: "GET", Description: "Starred items (ID3)", Params: nil, Auth: true},

	// Section 10: Bookmarks (v1-core)
	{Name: "getBookmarks", Method: "GET", Description: "User bookmarks", Params: nil, Auth: true},

	// Section 11: Shares (v1-core)
	{Name: "getShares", Method: "GET", Description: "User shares", Params: nil, Auth: true},

	// Section 12: User Management (v1-core)
	{Name: "getUser", Method: "GET", Description: "User details", Params: map[string]string{"username": "admin"}, Auth: true},
	{Name: "getUsers", Method: "GET", Description: "List users", Params: nil, Auth: true},

	// Section 13: Podcasts (v1-late-wave)
	{Name: "getPodcasts", Method: "GET", Description: "Podcast channels", Params: nil, Auth: true},
	{Name: "getNewestPodcasts", Method: "GET", Description: "Recent episodes", Params: nil, Auth: true},

	// Section 14: Internet Radio (v1-late-wave)
	{Name: "getInternetRadioStations", Method: "GET", Description: "Radio stations", Params: nil, Auth: true},

	// Section 15: Chat (v1-late-wave)
	{Name: "getChatMessages", Method: "GET", Description: "Chat messages", Params: nil, Auth: true},

	// Section 16: Lyrics (v1-late-wave)
	{Name: "getLyrics", Method: "GET", Description: "Fetch lyrics", Params: map[string]string{"artist": "Test", "title": "Test"}, Auth: true},

	// Section 17: Last.fm Integration (v1-late-wave)
	{Name: "getArtistInfo", Method: "GET", Description: "Artist info", Params: map[string]string{"id": "1"}, Auth: true},
	{Name: "getArtistInfo2", Method: "GET", Description: "ID3 artist info", Params: map[string]string{"id": "1"}, Auth: true},
	{Name: "getSimilarSongs", Method: "GET", Description: "Similar songs", Params: map[string]string{"id": "1"}, Auth: true},
	{Name: "getSimilarSongs2", Method: "GET", Description: "ID3 similar songs", Params: map[string]string{"id": "1"}, Auth: true},
	{Name: "getTopSongs", Method: "GET", Description: "Top songs", Params: map[string]string{"artist": "Test"}, Auth: true},

	// Error responses (special fixtures)
	{Name: "auth-failure", Method: "GET", Description: "Auth failure response", Params: map[string]string{"u": "invalid", "p": "wrong"}, Auth: false},
	{Name: "missing-parameter", Method: "GET", Description: "Missing param response", Params: nil, Auth: false},
	{Name: "not-found", Method: "GET", Description: "Not found response", Params: map[string]string{"id": "99999999"}, Auth: true},
}

func main() {
	server := flag.String("server", defaultServer, "Java reference server URL")
	user := flag.String("user", defaultUser, "Username for authentication")
	pass := flag.String("pass", defaultPass, "Password for authentication")
	output := flag.String("output", defaultOutput, "Output directory for fixtures")
	endpoint := flag.String("endpoint", "", "Capture specific endpoint only")
	_ = flag.String("format", defaultFormat, "Output format (xml, reserved)")
	flag.Parse()

	ctx := context.Background()

	if *endpoint != "" {
		// Capture single endpoint
		for _, ep := range inScopeEndpoints {
			if ep.Name == *endpoint {
				if err := captureEndpoint(ctx, *server, *user, *pass, *output, ep); err != nil {
					fmt.Fprintf(os.Stderr, "Error capturing %s: %v\n", ep.Name, err)
					os.Exit(1)
				}
				return
			}
		}
		fmt.Fprintf(os.Stderr, "Unknown endpoint: %s\n", *endpoint)
		os.Exit(1)
	}

	// Capture all endpoints
	captured := 0
	failed := 0
	for _, ep := range inScopeEndpoints {
		if err := captureEndpoint(ctx, *server, *user, *pass, *output, ep); err != nil {
			fmt.Fprintf(os.Stderr, "WARN: Failed to capture %s: %v\n", ep.Name, err)
			failed++
		} else {
			captured++
		}
	}

	fmt.Printf("\nCapture complete: %d captured, %d failed\n", captured, failed)
}

// captureEndpoint captures a single endpoint and saves the fixture
func captureEndpoint(ctx context.Context, server, user, pass, outputDir string, ep EndpointDefinition) error {
	fmt.Printf("Capturing %s...", ep.Name)

	url := buildURL(server, ep.Name, user, pass, ep.Params)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	client := &http.Client{Timeout: requestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf(" FAILED (request error)\n")
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf(" FAILED (read error)\n")
		return fmt.Errorf("read response: %w", err)
	}

	// Normalize the response
	normalized := normalizeResponse(body, ep.Name)

	// Create fixture file
	fixturePath := filepath.Join(outputDir, ep.Name+"-response.xml")
	if err := os.WriteFile(fixturePath, normalized, 0644); err != nil {
		fmt.Printf(" FAILED (write error)\n")
		return fmt.Errorf("write fixture: %w", err)
	}

	fmt.Printf(" OK -> %s\n", fixturePath)
	return nil
}

// buildURL constructs the Subsonic API URL with authentication
func buildURL(server, endpoint, user, pass string, params map[string]string) string {
	query := url.Values{}
	query.Set("u", user)
	query.Set("p", pass)
	query.Set("v", apiVersion)
	query.Set("c", apiClient)
	query.Set("f", "xml")

	// Add endpoint-specific params
	for k, v := range params {
		query.Set(k, v)
	}

	return fmt.Sprintf("%s/rest/%s.view?%s", server, endpoint, query.Encode())
}

// normalizeResponse normalizes dynamic values in the response
func normalizeResponse(body []byte, endpointName string) []byte {
	// Normalize timestamps to placeholder
	// Match patterns like: lastModified="1234567890123"
	timestampPattern := regexp.MustCompile(`(lastModified|created|changed|starred|expires|lastVisited|publishDate)="[^"]*"`)
	body = timestampPattern.ReplaceAll(body, []byte(`$1="NORMALIZED_TIMESTAMP"`))

	// Normalize date-time patterns: 2023-01-15T10:30:00
	datetimePattern := regexp.MustCompile(`(licenseExpires|trialExpires)="[^"]*"`)
	body = datetimePattern.ReplaceAll(body, []byte(`$1="NORMALIZED_DATETIME"`))

	body = formatXML(body)

	// Add header comment
	header := buildFixtureHeader(endpointName)
	return append(header, body...)
}

// buildFixtureHeader creates the XML header and documentation comment
func buildFixtureHeader(endpointName string) []byte {
	ep := findEndpoint(endpointName)

	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	buf.WriteByte('\n')
	buf.WriteString("<!--\n")
	buf.WriteString(fmt.Sprintf("  Golden fixture for REST API %s response.\n", endpointName))
	buf.WriteString("  \n")
	buf.WriteString(fmt.Sprintf("  Endpoint: /rest/%s.view\n", endpointName))
	buf.WriteString(fmt.Sprintf("  Method: %s\n", ep.Method))
	if ep.Auth {
		buf.WriteString("  Auth: Required (u + p or u + s + t)\n")
	} else {
		buf.WriteString("  Auth: Optional\n")
	}
	buf.WriteString("  \n")
	buf.WriteString(fmt.Sprintf("  Description: %s\n", ep.Description))
	buf.WriteString("  \n")
	if len(ep.Params) > 0 {
		buf.WriteString("  Required params:\n")
		// Sort params for consistent output
		keys := make([]string, 0, len(ep.Params))
		for k := range ep.Params {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			buf.WriteString(fmt.Sprintf("    - %s: %s\n", k, ep.Params[k]))
		}
	}
	buf.WriteString("  \n")
	buf.WriteString("  API Version: 1.13.0\n")
	buf.WriteString("  Schema: subsonic-rest-api.xsd\n")
	buf.WriteString("-->\n")

	return buf.Bytes()
}

// findEndpoint finds the endpoint definition by name
func findEndpoint(name string) EndpointDefinition {
	for _, ep := range inScopeEndpoints {
		if ep.Name == name {
			return ep
		}
	}
	return EndpointDefinition{Name: name, Description: "Unknown endpoint"}
}

// GenerateToken creates an auth token from password and salt
// Token format: t = md5(password + salt)
func GenerateToken(password, salt string) string {
	hash := md5.Sum([]byte(password + salt))
	return fmt.Sprintf("%x", hash)
}

// ErrorResponse creates a standardized error response fixture
func ErrorResponse(code int, message string) []byte {
	return []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!--
  Golden fixture for REST API error response.
  Error code: %d
  Message: %s
-->
<subsonic-response xmlns="http://subsonic.org/restapi" 
                   status="failed" 
                   version="1.13.0">
    <error code="%d" message="%s"/>
</subsonic-response>`, code, message, code, message))
}

func formatXML(input []byte) []byte {
	var buf bytes.Buffer
	buf.Grow(len(input) + len(input)/4)

	indent := 0
	for i := 0; i < len(input); i++ {
		c := input[i]
		switch c {
		case '<':
			if i+1 < len(input) && input[i+1] == '/' {
				indent--
			}
			for j := 0; j < indent; j++ {
				buf.WriteString("    ")
			}
			buf.WriteByte(c)
		case '>':
			buf.WriteByte(c)
			if i+1 < len(input) && input[i+1] == '<' {
				buf.WriteByte('\n')
			}
			if i > 0 && input[i-1] != '/' && !(i > 1 && input[i-1] == ' ' && input[i-2] == '/') {
				if i+1 < len(input) && input[i+1] != '<' && input[i+1] != '\n' {
					continue
				}
				if i+1 < len(input) && input[i+1] == '<' && input[i+1] != '/' {
					indent++
				}
			}
		case '\n', '\r', '\t':
			continue
		case ' ':
			if buf.Len() > 0 {
				last := buf.Bytes()[buf.Len()-1]
				if last == '>' || last == '\n' || last == ' ' {
					continue
				}
			}
			buf.WriteByte(c)
		default:
			buf.WriteByte(c)
		}
	}
	return buf.Bytes()
}
