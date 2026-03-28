package scan

import (
	"os"
	"path/filepath"
	"strings"
)

// MediaType represents the type of media file.
type MediaType string

const (
	MediaTypeMusic   MediaType = "music"
	MediaTypeVideo   MediaType = "video"
	MediaTypeAudio   MediaType = "audio" // Non-music audio (podcast, audiobook, etc.)
	MediaTypeUnknown MediaType = "unknown"
)

// FileMetadata holds extracted metadata from a media file.
type FileMetadata struct {
	Title             *string
	Album             *string
	Artist            *string
	AlbumArtist       *string
	Genre             *string
	DiscNumber        *int
	TrackNumber       *int
	Year              *int
	BitRate           *int
	DurationSeconds   *int
	IsVariableBitRate bool
}

// MediaTypeDetector determines the media type of a file.
type MediaTypeDetector interface {
	Detect(path string, info os.FileInfo) MediaType
	ExtractMetadata(path string, info os.FileInfo) *FileMetadata
}

// DefaultMediaTypeDetector implements media type detection.
type DefaultMediaTypeDetector struct{}

// Detect determines the media type based on file extension.
func (d *DefaultMediaTypeDetector) Detect(path string, info os.FileInfo) MediaType {
	if info.IsDir() {
		return MediaTypeUnknown // Directories don't have a media type
	}

	ext := strings.ToLower(filepath.Ext(path))

	// Music formats
	musicExts := map[string]bool{
		".mp3": true, ".flac": true, ".ogg": true, ".m4a": true,
		".aac": true, ".wma": true, ".ape": true, ".wav": true,
		".alac": true, ".opus": true, ".aiff": true, ".m4b": true,
	}
	if musicExts[ext] {
		return MediaTypeMusic
	}

	// Video formats
	videoExts := map[string]bool{
		".mp4": true, ".mkv": true, ".avi": true, ".mov": true,
		".wmv": true, ".flv": true, ".webm": true, ".m4v": true,
		".mpeg": true, ".mpg": true, ".3gp": true,
	}
	if videoExts[ext] {
		return MediaTypeVideo
	}

	// Audio formats (non-music)
	audioExts := map[string]bool{
		".aax": true, // Audible audiobook
	}
	if audioExts[ext] {
		return MediaTypeAudio
	}

	return MediaTypeUnknown
}

// ExtractMetadata extracts metadata from a media file.
// This is a placeholder - in production, this would use a library like
// taglib or ffmpeg to extract actual metadata.
func (d *DefaultMediaTypeDetector) ExtractMetadata(path string, info os.FileInfo) *FileMetadata {
	// Placeholder implementation - returns empty metadata
	// Real implementation would use audio/video metadata extraction library
	return &FileMetadata{}
}
