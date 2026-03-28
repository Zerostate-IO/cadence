// Package storage provides the storage abstraction layer for media files.
//
// This package defines interfaces for accessing media files from various
// storage backends: local filesystems, NAS mounts, and S3-compatible
// object storage. The abstraction allows media-service and worker to
// work with media files without knowing the underlying storage mechanism.
//
// Storage backends:
//   - LocalBackend: direct filesystem access for local paths
//   - NASBackend: filesystem access for network-mounted paths
//   - S3Backend: S3-compatible object storage (MinIO, AWS S3, etc.)
//
// All backends implement the common Backend interface which provides
// read, write, and metadata operations.
package storage

import (
	"io"
	"time"
)

// Backend defines the interface for storage backends.
type Backend interface {
	// Open opens a file for reading.
	Open(path string) (io.ReadCloser, error)

	// Stat returns file metadata.
	Stat(path string) (FileInfo, error)

	// List returns files in a directory.
	List(path string) ([]FileInfo, error)

	// Exists checks if a file exists.
	Exists(path string) bool

	// Write writes data to a file (for cache/transcode output).
	Write(path string, r io.Reader) error

	// Delete removes a file.
	Delete(path string) error
}

// FileInfo contains file metadata.
type FileInfo struct {
	Name    string
	Path    string
	Size    int64
	ModTime time.Time
	IsDir   bool
}

// LocalBackend implements Backend for local filesystem paths.
type LocalBackend struct {
	basePath string
}

// NewLocalBackend creates a new local storage backend.
func NewLocalBackend(basePath string) *LocalBackend {
	return &LocalBackend{basePath: basePath}
}

// S3Backend implements Backend for S3-compatible object storage.
type S3Backend struct {
	endpoint string
	bucket   string
	// Additional S3 client fields will be added when implemented
}

// NewS3Backend creates a new S3 storage backend.
func NewS3Backend(endpoint, bucket string) *S3Backend {
	return &S3Backend{
		endpoint: endpoint,
		bucket:   bucket,
	}
}
