package scan

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type AudiobookFolderClassifier interface {
	IsAudiobookFolder(dirPath string) bool
}

type FileExistsFunc func(path string) bool

func defaultFileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

var audiobookMarkerFiles = []string{
	"audiobook.json",
	"metadata.opf",
	"book.nfo",
	"audiobook.nfo",
}

var audiobookMarkerExtensions = []string{".nfo"}

type DefaultAudiobookFolderClassifier struct {
	mu         sync.RWMutex
	cache      map[string]bool
	fileExists FileExistsFunc
}

func NewAudiobookFolderClassifier(fileExists FileExistsFunc) *DefaultAudiobookFolderClassifier {
	if fileExists == nil {
		fileExists = defaultFileExists
	}
	return &DefaultAudiobookFolderClassifier{
		cache:      make(map[string]bool),
		fileExists: fileExists,
	}
}

func (c *DefaultAudiobookFolderClassifier) IsAudiobookFolder(dirPath string) bool {
	c.mu.RLock()
	if result, ok := c.cache[dirPath]; ok {
		c.mu.RUnlock()
		return result
	}
	c.mu.RUnlock()

	result := c.checkMarkerFiles(dirPath)

	c.mu.Lock()
	c.cache[dirPath] = result
	c.mu.Unlock()

	return result
}

func (c *DefaultAudiobookFolderClassifier) checkMarkerFiles(dirPath string) bool {
	for _, marker := range audiobookMarkerFiles {
		if c.fileExists(filepath.Join(dirPath, marker)) {
			return true
		}
	}
	return false
}

func (c *DefaultAudiobookFolderClassifier) Reset() {
	c.mu.Lock()
	c.cache = make(map[string]bool)
	c.mu.Unlock()
}

var multiFileAudiobookExts = map[string]bool{
	".mp3":  true,
	".flac": true,
}

func isMultiFileAudiobookExt(ext string) bool {
	return multiFileAudiobookExts[ext]
}

func parentDir(filePath string) string {
	dir := filepath.Dir(filePath)
	if dir == "." {
		return ""
	}
	return dir
}

func isAudiobookMarkerExtension(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	for _, marker := range audiobookMarkerExtensions {
		if ext == marker {
			return true
		}
	}
	return false
}
