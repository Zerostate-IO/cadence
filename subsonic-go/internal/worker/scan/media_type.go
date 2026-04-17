package scan

import (
	"os"
	"path/filepath"
	"strings"
)

// MediaType represents the type of media file.
type MediaType string

const (
	MediaTypeMusic     MediaType = "music"
	MediaTypeVideo     MediaType = "video"
	MediaTypeAudio     MediaType = "audio"
	MediaTypeAudiobook MediaType = "audiobook"
	MediaTypeUnknown   MediaType = "unknown"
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
	// Audiobook-specific fields
	Narrator       *string
	Author         *string
	SeriesName     *string
	SeriesPosition *string
	// Chapters is non-nil when embedded chapter data was extracted.
	// Each ChapterEntry has Title, StartMillis, and DurationMillis.
	Chapters []ChapterEntry
}

// ChapterEntry represents a single chapter within an audiobook file.
type ChapterEntry struct {
	Title          string
	StartMillis    int64
	DurationMillis int64
}

// MediaTypeDetector determines the media type of a file.
type MediaTypeDetector interface {
	Detect(path string, info os.FileInfo) MediaType
	ExtractMetadata(path string, info os.FileInfo) *FileMetadata
}

// DefaultMediaTypeDetector implements media type detection.
type DefaultMediaTypeDetector struct {
	// AudiobookClassifier is consulted for ambiguous formats (.mp3, .flac)
	// to determine if they belong to a multi-file audiobook folder.
	// If nil, .mp3 and .flac are always classified as music.
	AudiobookClassifier AudiobookFolderClassifier
}

// Detect determines the media type based on file extension and folder context.
func (d *DefaultMediaTypeDetector) Detect(path string, info os.FileInfo) MediaType {
	if info.IsDir() {
		return MediaTypeUnknown
	}

	ext := strings.ToLower(filepath.Ext(path))

	if ext == ".m4b" {
		return MediaTypeAudiobook
	}

	musicExts := map[string]bool{
		".mp3": true, ".flac": true, ".ogg": true, ".m4a": true,
		".aac": true, ".wma": true, ".ape": true, ".wav": true,
		".alac": true, ".opus": true, ".aiff": true,
	}
	if musicExts[ext] {
		if isMultiFileAudiobookExt(ext) && d.AudiobookClassifier != nil {
			dir := parentDir(path)
			if dir != "" && d.AudiobookClassifier.IsAudiobookFolder(dir) {
				return MediaTypeAudiobook
			}
		}
		return MediaTypeMusic
	}

	videoExts := map[string]bool{
		".mp4": true, ".mkv": true, ".avi": true, ".mov": true,
		".wmv": true, ".flv": true, ".webm": true, ".m4v": true,
		".mpeg": true, ".mpg": true, ".3gp": true,
	}
	if videoExts[ext] {
		return MediaTypeVideo
	}

	audioExts := map[string]bool{
		".aax": true,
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
