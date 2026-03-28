// Package domain defines the core domain types for the Subsonic media library.
//
// These types represent the canonical data model shared across all services.
// The domain model is storage-agnostic and focuses on business concepts
// rather than database representation.
//
// Key domain aggregates:
//   - MediaFile: individual track or video file
//   - Artist: musical artist with associated albums
//   - Album: collection of tracks
//   - Playlist: user-defined track collection
//   - User: application user with credentials and preferences
//   - Share: public sharing link for playlists or albums
//   - Bookmark: playback position tracker
//   - ScanJob: background scan task state
package domain

import "time"

// MediaFile represents a single audio or video file in the library.
type MediaFile struct {
	ID            int64
	Path          string
	Title         string
	Album         string
	Artist        string
	AlbumArtist   string
	DiscNumber    int
	TrackNumber   int
	Year          int
	Genre         string
	BitRate       int
	Duration      time.Duration
	FileSize      int64
	Format        string
	LastModified  time.Time
	CoverArtPath  string
	ParentID      int64
	MediaFolderID int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Artist represents a musical artist.
type Artist struct {
	ID           int64
	Name         string
	CoverArtPath string
	AlbumCount   int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Album represents a collection of tracks.
type Album struct {
	ID            int64
	Name          string
	ArtistID      int64
	Artist        string
	CoverArtPath  string
	Year          int
	Genre         string
	Duration      time.Duration
	TrackCount    int
	DiscCount     int
	MediaFolderID int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// User represents an application user.
type User struct {
	ID              int64
	Username        string
	Password        string // hashed
	Email           string
	IsAdmin         bool
	BytesStreamed   int64
	BytesDownloaded int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Playlist represents a user-defined collection of tracks.
type Playlist struct {
	ID        int64
	Name      string
	Comment   string
	OwnerID   int64
	IsPublic  bool
	Duration  time.Duration
	SongCount int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Share represents a public sharing link.
type Share struct {
	ID          int64
	PlaylistID  int64
	Description string
	ExpiresAt   *time.Time
	VisitCount  int
	CreatedAt   time.Time
}

// Bookmark represents a playback position tracker.
type Bookmark struct {
	ID          int64
	UserID      int64
	MediaFileID int64
	Position    time.Duration
	Comment     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ScanJob represents a background library scan task.
type ScanJob struct {
	ID            int64
	MediaFolderID int64
	Status        ScanStatus
	FilesScanned  int
	FilesAdded    int
	FilesUpdated  int
	FilesDeleted  int
	Error         string
	StartedAt     *time.Time
	CompletedAt   *time.Time
	CreatedAt     time.Time
}

// ScanStatus represents the state of a scan job.
type ScanStatus string

const (
	ScanStatusPending   ScanStatus = "pending"
	ScanStatusRunning   ScanStatus = "running"
	ScanStatusCompleted ScanStatus = "completed"
	ScanStatusFailed    ScanStatus = "failed"
)
