# ADR 0003: PostgreSQL Schema and Migration Framework

## Status

Accepted

## Context

The Go modernization of Subsonic requires a PostgreSQL schema that:
1. Preserves all domain data from the legacy HSQLDB schema
2. Supports efficient queries for library browsing, search, and streaming
3. Maintains compatibility with legacy client-facing identifiers
4. Enables clear service ownership boundaries

The legacy Java application used HSQLDB with an incremental schema migration approach (Schema25 through Schema53). The Go rebuild starts fresh with PostgreSQL and must define a complete baseline schema.

## Decision

### Schema Ownership by Service

Each aggregate root and its tables are owned by a single service:

| Aggregate | Owner Service | Tables |
|-----------|---------------|--------|
| User | core-app | `users`, `user_roles`, `user_settings` |
| MediaFolder | core-app (read), worker (write) | `media_folders`, `media_folder_users` |
| MediaFile | worker (write), all services (read) | `media_files` |
| Artist | worker (write), all services (read) | `artists`, `starred_artists` |
| Album | worker (write), all services (read) | `albums`, `starred_albums` |
| Playlist | core-app | `playlists`, `playlist_files`, `playlist_users` |
| Share | core-app | `shares`, `share_files` |
| Bookmark | core-app | `bookmarks` |
| Rating/Starred | core-app | `starred_media_files` |
| Player | core-app | `players` |
| Transcoding | media-service | `transcodings`, `player_transcodings` |
| Podcast | worker | `podcast_channels`, `podcast_episodes` |
| ScanJob | worker | `scan_jobs` |
| Session | core-app | `sessions` |
| Avatar | core-app | `avatars` |

### ID Policy: Internal PostgreSQL Keys with Legacy ID Translation

We use **internal PostgreSQL keys** for all primary keys and foreign keys, with a translation layer for legacy client-facing IDs.

**Rationale**:
- Legacy clients expect integer IDs (e.g., `id=42` in `/rest/getMusicDirectory.view?id=42`)
- Legacy HSQLDB used auto-increment integers that may not map cleanly to new sequences
- Some legacy IDs were hex-encoded path strings (handled in `RESTController.mapId()`)
- New system should have clean, sequential PostgreSQL keys

**Implementation**:
1. All tables use `BIGSERIAL` primary keys (`id` column)
2. Legacy external IDs are **NOT** stored in the database
3. API layer translates between legacy integer IDs and internal keys using a **stable mapping function**:
   - For media files: internal `id` IS the external ID (new system, new install)
   - Legacy hex-encoded path IDs are decoded server-side during request handling
4. No `legacy_id` columns - fresh install means new IDs
5. Import/bootstrap tooling assigns new sequential IDs during initial library scan

**Translation Rules** (in API compatibility layer):
```
Legacy hex-encoded path ID → decode to path → lookup by path → return internal ID
New numeric ID → use directly as internal key
```

### Migration Framework: golang-migrate

We adopt [golang-migrate](https://github.com/golang-migrate/migrate) as the migration tool:

**Rationale**:
- Go-native, widely adopted, actively maintained
- Supports embedded migrations via `io/fs` (Go 1.16+)
- Works with any database driver (we use `pgx` via `lib/pq` compatibility layer)
- Supports migration versioning and dirty state detection
- Simple CLI integration: `migrate -database $DSN -path ./migrations up`
- Handles paired `.up.sql` / `.down.sql` files correctly without version conflicts

**Migration Naming Convention**:
```
db/migrations/
  000001_baseline_schema.up.sql
  000001_baseline_schema.down.sql
  000002_add_xxx.up.sql
  000002_add_xxx.down.sql
```

**Version Tracking**:
- golang-migrate creates a `schema_migrations` table automatically
- Stores current version (single row with version number and dirty flag)
- Invalid/out-of-order migrations fail with clear error

**Why not goose**:
- Goose v3's embedded filesystem integration has a known issue with paired migration files
- The runtime fails with "duplicate version N detected" error when both `.up.sql` and `.down.sql` files exist for the same version
- This is a structural limitation in goose's file parsing that cannot be worked around without renaming or restructuring migration files

### Search Strategy: PostgreSQL Full-Text + Trigram

The schema includes search-optimized columns and indexes:

1. **Full-Text Search** (`tsvector`):
   - `media_files` table has `search_vector` column
   - Generated column from title, artist, album, genre
   - GIN index for fast full-text queries

2. **Trigram Search** (`pg_trgm` extension):
   - Enables fuzzy matching for partial strings
   - Indexes on `title`, `artist`, `album` columns
   - Supports `ILIKE` with better performance

3. **Index Strategy**:
   - B-tree indexes on all foreign keys
   - B-tree indexes on frequently filtered columns (present, type, folder_id)
   - GIN index on `search_vector`
   - GIN indexes (trigram) on searchable text columns

## Baseline Schema Design

### Core Tables

#### users
```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,  -- bcrypt or legacy enc: prefix
    email VARCHAR(255),
    is_ldap_authenticated BOOLEAN NOT NULL DEFAULT FALSE,
    bytes_streamed BIGINT NOT NULL DEFAULT 0,
    bytes_downloaded BIGINT NOT NULL DEFAULT 0,
    bytes_uploaded BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

#### user_roles
```sql
CREATE TABLE user_roles (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(50) NOT NULL,
    UNIQUE(user_id, role)
);
```

#### media_folders
```sql
CREATE TABLE media_folders (
    id BIGSERIAL PRIMARY KEY,
    path VARCHAR(1024) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    changed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

#### media_files
```sql
CREATE TABLE media_files (
    id BIGSERIAL PRIMARY KEY,
    path VARCHAR(1024) UNIQUE NOT NULL,
    folder_id BIGINT NOT NULL REFERENCES media_folders(id),
    media_type VARCHAR(20) NOT NULL,  -- MUSIC, PODCAST, AUDIOBOOK, VIDEO, DIRECTORY, ALBUM
    format VARCHAR(50),
    title VARCHAR(512),
    album VARCHAR(512),
    artist VARCHAR(512),
    album_artist VARCHAR(512),
    disc_number INTEGER,
    track_number INTEGER,
    year INTEGER,
    genre VARCHAR(255),
    bit_rate INTEGER,
    is_variable_bit_rate BOOLEAN NOT NULL DEFAULT FALSE,
    duration_seconds INTEGER,
    file_size BIGINT,
    width INTEGER,
    height INTEGER,
    cover_art_path VARCHAR(1024),
    parent_path VARCHAR(1024),
    play_count INTEGER NOT NULL DEFAULT 0,
    last_played_at TIMESTAMP,
    comment TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    changed_at TIMESTAMP,
    last_scanned_at TIMESTAMP,
    children_last_updated_at TIMESTAMP,
    is_present BOOLEAN NOT NULL DEFAULT TRUE,
    version INTEGER NOT NULL DEFAULT 4,
    -- Full-text search
    search_vector TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('english', COALESCE(title, '')), 'A') ||
        setweight(to_tsvector('english', COALESCE(artist, '')), 'B') ||
        setweight(to_tsvector('english', COALESCE(album, '')), 'B') ||
        setweight(to_tsvector('english', COALESCE(album_artist, '')), 'C') ||
        setweight(to_tsvector('english', COALESCE(genre, '')), 'D')
    ) STORED
);
```

#### artists
```sql
CREATE TABLE artists (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(512) UNIQUE NOT NULL,
    cover_art_path VARCHAR(1024),
    album_count INTEGER NOT NULL DEFAULT 0,
    last_scanned_at TIMESTAMP,
    is_present BOOLEAN NOT NULL DEFAULT TRUE,
    folder_id BIGINT REFERENCES media_folders(id),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

#### albums
```sql
CREATE TABLE albums (
    id BIGSERIAL PRIMARY KEY,
    path VARCHAR(1024),
    name VARCHAR(512) NOT NULL,
    artist VARCHAR(512) NOT NULL,
    song_count INTEGER NOT NULL DEFAULT 0,
    duration_seconds INTEGER NOT NULL DEFAULT 0,
    cover_art_path VARCHAR(1024),
    year INTEGER,
    genre VARCHAR(255),
    play_count INTEGER NOT NULL DEFAULT 0,
    last_played_at TIMESTAMP,
    comment TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    last_scanned_at TIMESTAMP,
    is_present BOOLEAN NOT NULL DEFAULT TRUE,
    folder_id BIGINT REFERENCES media_folders(id),
    UNIQUE(artist, name)
);
```

#### playlists
```sql
CREATE TABLE playlists (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    comment TEXT,
    is_public BOOLEAN NOT NULL DEFAULT FALSE,
    file_count INTEGER NOT NULL DEFAULT 0,
    duration_seconds INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    changed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    imported_from VARCHAR(255)
);
```

#### playlist_files
```sql
CREATE TABLE playlist_files (
    id BIGSERIAL PRIMARY KEY,
    playlist_id BIGINT NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
    media_file_id BIGINT NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    UNIQUE(playlist_id, position)
);
```

#### playlist_users
```sql
CREATE TABLE playlist_users (
    id BIGSERIAL PRIMARY KEY,
    playlist_id BIGINT NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    UNIQUE(playlist_id, username)
);
```

#### shares
```sql
CREATE TABLE shares (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP,
    last_visited_at TIMESTAMP,
    visit_count INTEGER NOT NULL DEFAULT 0
);
```

#### share_files
```sql
CREATE TABLE share_files (
    id BIGSERIAL PRIMARY KEY,
    share_id BIGINT NOT NULL REFERENCES shares(id) ON DELETE CASCADE,
    path VARCHAR(1024) NOT NULL
);
```

#### bookmarks
```sql
CREATE TABLE bookmarks (
    id BIGSERIAL PRIMARY KEY,
    media_file_id BIGINT NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    position_millis BIGINT NOT NULL,
    comment TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    changed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(media_file_id, username)
);
```

#### starred_media_files
```sql
CREATE TABLE starred_media_files (
    id BIGSERIAL PRIMARY KEY,
    media_file_id BIGINT NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(media_file_id, username)
);
```

#### starred_artists
```sql
CREATE TABLE starred_artists (
    id BIGSERIAL PRIMARY KEY,
    artist_id BIGINT NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(artist_id, username)
);
```

#### starred_albums
```sql
CREATE TABLE starred_albums (
    id BIGSERIAL PRIMARY KEY,
    album_id BIGINT NOT NULL REFERENCES albums(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(album_id, username)
);
```

#### genres
```sql
CREATE TABLE genres (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    song_count INTEGER NOT NULL DEFAULT 0,
    album_count INTEGER NOT NULL DEFAULT 0
);
```

#### players
```sql
CREATE TABLE players (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255),
    username VARCHAR(50) REFERENCES users(username) ON DELETE SET NULL,
    ip_address VARCHAR(50),
    user_agent VARCHAR(255),
    client_id VARCHAR(255),
    type VARCHAR(50),
    technology VARCHAR(50),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMP
);
```

#### transcodings
```sql
CREATE TABLE transcodings (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    source_format VARCHAR(50) NOT NULL,
    target_format VARCHAR(50) NOT NULL,
    step1_command VARCHAR(512),
    step2_command VARCHAR(512,
    is_default BOOLEAN NOT NULL DEFAULT FALSE
);
```

#### player_transcodings
```sql
CREATE TABLE player_transcodings (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    transcoding_id BIGINT NOT NULL REFERENCES transcodings(id) ON DELETE CASCADE,
    UNIQUE(player_id, transcoding_id)
);
```

#### podcast_channels
```sql
CREATE TABLE podcast_channels (
    id BIGSERIAL PRIMARY KEY,
    url VARCHAR(1024) UNIQUE NOT NULL,
    title VARCHAR(512),
    description TEXT,
    image_url VARCHAR(1024),
    status VARCHAR(50) NOT NULL DEFAULT 'new',
    error_message TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

#### podcast_episodes
```sql
CREATE TABLE podcast_episodes (
    id BIGSERIAL PRIMARY KEY,
    channel_id BIGINT NOT NULL REFERENCES podcast_channels(id) ON DELETE CASCADE,
    url VARCHAR(1024) NOT NULL,
    title VARCHAR(512),
    description TEXT,
    publish_date TIMESTAMP,
    duration_seconds INTEGER,
    bytes_total BIGINT,
    bytes_downloaded BIGINT NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'new',
    error_message TEXT,
    media_file_id BIGINT REFERENCES media_files(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

#### scan_jobs
```sql
CREATE TABLE scan_jobs (
    id BIGSERIAL PRIMARY KEY,
    media_folder_id BIGINT REFERENCES media_folders(id) ON DELETE SET NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    files_scanned INTEGER NOT NULL DEFAULT 0,
    files_added INTEGER NOT NULL DEFAULT 0,
    files_updated INTEGER NOT NULL DEFAULT 0,
    files_deleted INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

#### avatars
```sql
CREATE TABLE avatars (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    mime_type VARCHAR(100),
    data BYTEA
);
```

#### user_settings
```sql
CREATE TABLE user_settings (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    locale VARCHAR(20),
    theme_id VARCHAR(255),
    final_version_notification BOOLEAN NOT NULL DEFAULT TRUE,
    beta_version_notification BOOLEAN NOT NULL DEFAULT FALSE,
    song_notification BOOLEAN NOT NULL DEFAULT TRUE,
    -- Visibility settings (main and playlist)
    main_track_number BOOLEAN NOT NULL DEFAULT TRUE,
    main_artist BOOLEAN NOT NULL DEFAULT TRUE,
    main_album BOOLEAN NOT NULL DEFAULT TRUE,
    main_genre BOOLEAN NOT NULL DEFAULT TRUE,
    main_year BOOLEAN NOT NULL DEFAULT TRUE,
    main_bit_rate BOOLEAN NOT NULL DEFAULT FALSE,
    main_duration BOOLEAN NOT NULL DEFAULT TRUE,
    main_format BOOLEAN NOT NULL DEFAULT FALSE,
    main_file_size BOOLEAN NOT NULL DEFAULT FALSE,
    playlist_track_number BOOLEAN NOT NULL DEFAULT TRUE,
    playlist_artist BOOLEAN NOT NULL DEFAULT TRUE,
    playlist_album BOOLEAN NOT NULL DEFAULT TRUE,
    playlist_genre BOOLEAN NOT NULL DEFAULT TRUE,
    playlist_year BOOLEAN NOT NULL DEFAULT TRUE,
    playlist_bit_rate BOOLEAN NOT NULL DEFAULT FALSE,
    playlist_duration BOOLEAN NOT NULL DEFAULT TRUE,
    playlist_format BOOLEAN NOT NULL DEFAULT FALSE,
    playlist_file_size BOOLEAN NOT NULL DEFAULT FALSE,
    -- Last.fm integration
    last_fm_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    last_fm_username VARCHAR(255),
    last_fm_password_hash VARCHAR(255),
    -- Transcode and playback
    transcode_scheme VARCHAR(50) NOT NULL DEFAULT 'OFF',
    show_now_playing BOOLEAN NOT NULL DEFAULT TRUE,
    selected_music_folder_id BIGINT REFERENCES media_folders(id),
    party_mode_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    now_playing_allowed BOOLEAN NOT NULL DEFAULT TRUE,
    -- UI preferences
    avatar_scheme VARCHAR(20) NOT NULL DEFAULT 'NONE',
    system_avatar_id BIGINT REFERENCES avatars(id),
    changed_at TIMESTAMP,
    show_chat BOOLEAN NOT NULL DEFAULT TRUE,
    show_artist_info BOOLEAN NOT NULL DEFAULT TRUE,
    auto_hide_play_queue BOOLEAN NOT NULL DEFAULT TRUE,
    view_as_list BOOLEAN NOT NULL DEFAULT FALSE,
    default_album_list VARCHAR(50) NOT NULL DEFAULT 'random',
    queue_following_songs BOOLEAN NOT NULL DEFAULT TRUE,
    show_side_bar BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### Indexes

```sql
-- Full-text search on media files
CREATE INDEX idx_media_files_search ON media_files USING GIN(search_vector);

-- Trigram indexes for fuzzy matching
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX idx_media_files_title_trgm ON media_files USING GIN(title gin_trgm_ops);
CREATE INDEX idx_media_files_artist_trgm ON media_files USING GIN(artist gin_trgm_ops);
CREATE INDEX idx_media_files_album_trgm ON media_files USING GIN(album gin_trgm_ops);
CREATE INDEX idx_artists_name_trgm ON artists USING GIN(name gin_trgm_ops);
CREATE INDEX idx_albums_name_trgm ON albums USING GIN(name gin_trgm_ops);

-- Foreign key indexes
CREATE INDEX idx_media_files_folder_id ON media_files(folder_id);
CREATE INDEX idx_albums_folder_id ON albums(folder_id);
CREATE INDEX idx_artists_folder_id ON artists(folder_id);
CREATE INDEX idx_playlist_files_playlist_id ON playlist_files(playlist_id);
CREATE INDEX idx_playlist_files_media_file_id ON playlist_files(media_file_id);
CREATE INDEX idx_starred_media_files_media_file_id ON starred_media_files(media_file_id);
CREATE INDEX idx_starred_media_files_username ON starred_media_files(username);
CREATE INDEX idx_starred_artists_artist_id ON starred_artists(artist_id);
CREATE INDEX idx_starred_albums_album_id ON starred_albums(album_id);
CREATE INDEX idx_bookmarks_media_file_id ON bookmarks(media_file_id);
CREATE INDEX idx_bookmarks_username ON bookmarks(username);
CREATE INDEX idx_podcast_episodes_channel_id ON podcast_episodes(channel_id);

-- Query optimization indexes
CREATE INDEX idx_media_files_type_present ON media_files(media_type, is_present);
CREATE INDEX idx_media_files_parent_path ON media_files(parent_path);
CREATE INDEX idx_media_files_present ON media_files(is_present);
CREATE INDEX idx_albums_present ON albums(is_present);
CREATE INDEX idx_artists_present ON artists(is_present);
CREATE INDEX idx_podcast_episodes_url ON podcast_episodes(url);
CREATE INDEX idx_players_username ON players(username);
CREATE INDEX idx_players_client_id ON players(client_id);
```

## Consequences

### Positive
- Clean separation between internal keys and external API identifiers
- PostgreSQL-specific features (tsvector, pg_trgm) enable efficient search
- golang-migrate provides versioned, reversible migrations with proper paired-file support
- Clear service ownership of tables supports future operational separation
- Fresh install approach eliminates legacy data migration complexity

### Negative
- No automatic data migration from legacy HSQLDB (intentional)
- Legacy clients expecting specific ID values will get new IDs (fresh install assumption)
- Requires `pg_trgm` extension installation in PostgreSQL

### Mitigations
- Import/bootstrap tooling provides path-based resolution for fresh libraries
- Legacy hex-encoded path IDs still work via translation layer in API
- Documentation clearly states this is a fresh-server deployment model

## References

- Legacy DAO layer: `subsonic-main/src/main/java/net/sourceforge/subsonic/dao/`
- Service boundaries: ADR 0002
- ID mapping behavior: `RESTController.mapId()` in legacy Java
- golang-migrate tool: https://github.com/golang-migrate/migrate
