// Package repo provides repository interfaces and PostgreSQL implementations
// for the core Subsonic data access layer.
//
// Repository responsibilities:
//   - MediaFolderRepository: Music folder configuration and access control
//   - ArtistRepository: Artist metadata and album counts
//   - AlbumRepository: Album metadata and track information
//   - MediaFileRepository: Track/directory metadata and path-based lookups
//   - GenreRepository: Genre statistics and song listings
//   - SearchRepository: Full-text and trigram search operations
//
// All repositories use the shared db.Pool for connection management
// and follow PostgreSQL-backed patterns using pgx.
package repo
