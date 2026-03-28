// Package contracts defines the internal service-to-service communication contracts.
//
// This file contains the HTTP/JSON request and response types used for
// internal communication between core-app and media-service for streaming
// and cover art operations.
package contracts

import (
	"time"
)

// Internal header names for auth context passed from core-app to media-service.
const (
	// HeaderUsername is the internal header containing the authenticated username.
	HeaderUsername = "X-Subsonic-Username"
	// HeaderClientID is the internal header containing the client identifier.
	HeaderClientID = "X-Subsonic-Client"
	// HeaderRequestID is the internal header for request tracing.
	HeaderRequestID = "X-Request-ID"
)

// StreamRequest represents a streaming request from core-app to media-service.
type StreamRequest struct {
	// MediaFileID is the internal ID of the media file to stream.
	MediaFileID int64 `json:"media_file_id"`
	// Format is the preferred output format (e.g., "mp3", "raw").
	// Empty means use the original format.
	Format string `json:"format,omitempty"`
	// MaxBitRate is the maximum bitrate in kbps. 0 means unlimited.
	MaxBitRate int `json:"max_bit_rate,omitempty"`
	// OffsetSeconds is the time offset in seconds for seeking.
	OffsetSeconds float64 `json:"offset_seconds,omitempty"`
	// EstimateContentLength requests the server to estimate content length.
	EstimateContentLength bool `json:"estimate_content_length,omitempty"`
}

// StreamResponse contains metadata about the stream being served.
// The actual stream data is written directly to the HTTP response body.
type StreamResponse struct {
	// ContentType is the MIME type of the stream.
	ContentType string `json:"content_type"`
	// ContentLength is the size in bytes, or 0 if unknown/streaming.
	ContentLength int64 `json:"content_length,omitempty"`
	// Duration is the total duration of the media.
	Duration time.Duration `json:"duration,omitempty"`
	// AcceptRanges indicates byte-range requests are supported.
	AcceptRanges bool `json:"accept_ranges"`
}

// DownloadRequest represents a download request from core-app to media-service.
type DownloadRequest struct {
	// MediaFileID is the internal ID of the media file to download.
	MediaFileID int64 `json:"media_file_id"`
}

// DownloadResponse contains metadata about the download.
// The actual file data is written directly to the HTTP response body.
type DownloadResponse struct {
	// ContentType is the MIME type of the file.
	ContentType string `json:"content_type"`
	// ContentLength is the file size in bytes.
	ContentLength int64 `json:"content_length"`
	// Filename is the suggested filename for the download.
	Filename string `json:"filename"`
}

// CoverArtRequest represents a cover art retrieval request.
type CoverArtRequest struct {
	// EntityID is the ID of the entity (media file, album, artist, or playlist).
	EntityID int64 `json:"entity_id"`
	// EntityType is the type of entity: "mediafile", "album", "artist", or "playlist".
	EntityType string `json:"entity_type"`
	// Size is the requested size in pixels. 0 means original size.
	Size int `json:"size,omitempty"`
}

// CoverArtResponse contains metadata about the cover art being served.
// The actual image data is written directly to the HTTP response body.
type CoverArtResponse struct {
	// ContentType is the MIME type of the image (e.g., "image/jpeg").
	ContentType string `json:"content_type"`
	// ContentLength is the image size in bytes.
	ContentLength int64 `json:"content_length"`
}

// MediaInfo contains essential media file information needed by media-service.
// This is provided by core-app to avoid media-service needing database access.
type MediaInfo struct {
	// ID is the internal media file ID.
	ID int64 `json:"id"`
	// Path is the absolute filesystem path to the media file.
	Path string `json:"path"`
	// Format is the file format (e.g., "mp3", "flac", "m4a").
	Format string `json:"format"`
	// FileSize is the file size in bytes.
	FileSize int64 `json:"file_size"`
	// DurationSeconds is the media duration in seconds.
	DurationSeconds int `json:"duration_seconds,omitempty"`
	// BitRate is the bitrate in kbps.
	BitRate int `json:"bit_rate,omitempty"`
	// CoverArtPath is the path to the cover art file, if separate.
	CoverArtPath string `json:"cover_art_path,omitempty"`
	// Title is the track title (for download filename).
	Title string `json:"title,omitempty"`
	// Artist is the artist name (for download filename).
	Artist string `json:"artist,omitempty"`
	// Width is the video width in pixels (for video files).
	Width int `json:"width,omitempty"`
	// Height is the video height in pixels (for video files).
	Height int `json:"height,omitempty"`
	// IsVideo indicates whether this is a video file.
	IsVideo bool `json:"is_video,omitempty"`
}

// CoverArtInfo contains cover art metadata for albums, artists, playlists.
type CoverArtInfo struct {
	// ID is the entity ID.
	ID int64 `json:"id"`
	// CoverArtPath is the path to the cover art file.
	CoverArtPath string `json:"cover_art_path"`
}

// ErrorResponse represents an error from media-service.
type ErrorResponse struct {
	// Code is the error code (similar to Subsonic error codes).
	Code int `json:"code"`
	// Message is the human-readable error message.
	Message string `json:"message"`
}

// Error codes for media-service errors.
const (
	ErrCodeNotFound        = 70 // Data not found
	ErrCodeUnauthorized    = 40 // Wrong username/password
	ErrCodeForbidden       = 50 // User not authorized
	ErrCodeInternalError   = 0  // Generic error
	ErrCodeMediaNotFound   = 70 // Media file not found
	ErrCodeCoverArtMissing = 70 // No cover art available
)
