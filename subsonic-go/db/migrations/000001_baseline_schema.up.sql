-- +goose Up
-- +goose NO TRANSACTION

-- Baseline schema for Subsonic Go
-- This migration creates the complete initial schema from empty state.
-- Version: 1 (baseline)
-- Date: 2026-03-26

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS pg_trgm;

--------------------------------------------------------------------------------
-- Users and Authentication
--------------------------------------------------------------------------------

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    is_ldap_authenticated BOOLEAN NOT NULL DEFAULT FALSE,
    bytes_streamed BIGINT NOT NULL DEFAULT 0,
    bytes_downloaded BIGINT NOT NULL DEFAULT 0,
    bytes_uploaded BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE user_roles (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(50) NOT NULL,
    UNIQUE(user_id, role)
);

CREATE INDEX idx_user_roles_user_id ON user_roles(user_id);

--------------------------------------------------------------------------------
-- Avatars (referenced by user_settings)
--------------------------------------------------------------------------------

CREATE TABLE avatars (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    mime_type VARCHAR(100),
    data BYTEA
);

--------------------------------------------------------------------------------
-- User Settings
--------------------------------------------------------------------------------

CREATE TABLE user_settings (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    locale VARCHAR(20),
    theme_id VARCHAR(255),
    final_version_notification BOOLEAN NOT NULL DEFAULT TRUE,
    beta_version_notification BOOLEAN NOT NULL DEFAULT FALSE,
    song_notification BOOLEAN NOT NULL DEFAULT TRUE,
    -- Visibility settings (main)
    main_track_number BOOLEAN NOT NULL DEFAULT TRUE,
    main_artist BOOLEAN NOT NULL DEFAULT TRUE,
    main_album BOOLEAN NOT NULL DEFAULT TRUE,
    main_genre BOOLEAN NOT NULL DEFAULT TRUE,
    main_year BOOLEAN NOT NULL DEFAULT TRUE,
    main_bit_rate BOOLEAN NOT NULL DEFAULT FALSE,
    main_duration BOOLEAN NOT NULL DEFAULT TRUE,
    main_format BOOLEAN NOT NULL DEFAULT FALSE,
    main_file_size BOOLEAN NOT NULL DEFAULT FALSE,
    -- Visibility settings (playlist)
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
    selected_music_folder_id BIGINT,
    party_mode_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    now_playing_allowed BOOLEAN NOT NULL DEFAULT TRUE,
    -- UI preferences
    avatar_scheme VARCHAR(20) NOT NULL DEFAULT 'NONE',
    system_avatar_id BIGINT REFERENCES avatars(id) ON DELETE SET NULL,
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

--------------------------------------------------------------------------------
-- Media Folders
--------------------------------------------------------------------------------

CREATE TABLE media_folders (
    id BIGSERIAL PRIMARY KEY,
    path VARCHAR(1024) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    changed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE media_folder_users (
    id BIGSERIAL PRIMARY KEY,
    media_folder_id BIGINT NOT NULL REFERENCES media_folders(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    UNIQUE(media_folder_id, username)
);

CREATE INDEX idx_media_folder_users_folder_id ON media_folder_users(media_folder_id);
CREATE INDEX idx_media_folder_users_username ON media_folder_users(username);

--------------------------------------------------------------------------------
-- Media Files (core library entity)
--------------------------------------------------------------------------------

CREATE TABLE media_files (
    id BIGSERIAL PRIMARY KEY,
    path VARCHAR(1024) UNIQUE NOT NULL,
    folder_id BIGINT NOT NULL REFERENCES media_folders(id),
    media_type VARCHAR(20) NOT NULL,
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
    -- Full-text search vector (generated column)
    search_vector TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('english', COALESCE(title, '')), 'A') ||
        setweight(to_tsvector('english', COALESCE(artist, '')), 'B') ||
        setweight(to_tsvector('english', COALESCE(album, '')), 'B') ||
        setweight(to_tsvector('english', COALESCE(album_artist, '')), 'C') ||
        setweight(to_tsvector('english', COALESCE(genre, '')), 'D')
    ) STORED
);

-- Media file indexes
CREATE INDEX idx_media_files_folder_id ON media_files(folder_id);
CREATE INDEX idx_media_files_type_present ON media_files(media_type, is_present);
CREATE INDEX idx_media_files_parent_path ON media_files(parent_path);
CREATE INDEX idx_media_files_present ON media_files(is_present);
CREATE INDEX idx_media_files_search ON media_files USING GIN(search_vector);
CREATE INDEX idx_media_files_title_trgm ON media_files USING GIN(title gin_trgm_ops);
CREATE INDEX idx_media_files_artist_trgm ON media_files USING GIN(artist gin_trgm_ops);
CREATE INDEX idx_media_files_album_trgm ON media_files USING GIN(album gin_trgm_ops);

--------------------------------------------------------------------------------
-- Artists
--------------------------------------------------------------------------------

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

CREATE INDEX idx_artists_folder_id ON artists(folder_id);
CREATE INDEX idx_artists_present ON artists(is_present);
CREATE INDEX idx_artists_name_trgm ON artists USING GIN(name gin_trgm_ops);

--------------------------------------------------------------------------------
-- Albums
--------------------------------------------------------------------------------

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

CREATE INDEX idx_albums_folder_id ON albums(folder_id);
CREATE INDEX idx_albums_present ON albums(is_present);
CREATE INDEX idx_albums_name_trgm ON albums USING GIN(name gin_trgm_ops);
CREATE INDEX idx_albums_artist ON albums(artist);

--------------------------------------------------------------------------------
-- Genres
--------------------------------------------------------------------------------

CREATE TABLE genres (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    song_count INTEGER NOT NULL DEFAULT 0,
    album_count INTEGER NOT NULL DEFAULT 0
);

--------------------------------------------------------------------------------
-- Playlists
--------------------------------------------------------------------------------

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

CREATE INDEX idx_playlists_username ON playlists(username);

CREATE TABLE playlist_files (
    id BIGSERIAL PRIMARY KEY,
    playlist_id BIGINT NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
    media_file_id BIGINT NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    UNIQUE(playlist_id, position)
);

CREATE INDEX idx_playlist_files_playlist_id ON playlist_files(playlist_id);
CREATE INDEX idx_playlist_files_media_file_id ON playlist_files(media_file_id);

CREATE TABLE playlist_users (
    id BIGSERIAL PRIMARY KEY,
    playlist_id BIGINT NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    UNIQUE(playlist_id, username)
);

CREATE INDEX idx_playlist_users_playlist_id ON playlist_users(playlist_id);
CREATE INDEX idx_playlist_users_username ON playlist_users(username);

--------------------------------------------------------------------------------
-- Shares
--------------------------------------------------------------------------------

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

CREATE INDEX idx_shares_username ON shares(username);

CREATE TABLE share_files (
    id BIGSERIAL PRIMARY KEY,
    share_id BIGINT NOT NULL REFERENCES shares(id) ON DELETE CASCADE,
    path VARCHAR(1024) NOT NULL
);

CREATE INDEX idx_share_files_share_id ON share_files(share_id);

--------------------------------------------------------------------------------
-- Bookmarks
--------------------------------------------------------------------------------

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

CREATE INDEX idx_bookmarks_media_file_id ON bookmarks(media_file_id);
CREATE INDEX idx_bookmarks_username ON bookmarks(username);

--------------------------------------------------------------------------------
-- Starred (Ratings/Favorites)
--------------------------------------------------------------------------------

CREATE TABLE starred_media_files (
    id BIGSERIAL PRIMARY KEY,
    media_file_id BIGINT NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(media_file_id, username)
);

CREATE INDEX idx_starred_media_files_media_file_id ON starred_media_files(media_file_id);
CREATE INDEX idx_starred_media_files_username ON starred_media_files(username);

CREATE TABLE starred_artists (
    id BIGSERIAL PRIMARY KEY,
    artist_id BIGINT NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(artist_id, username)
);

CREATE INDEX idx_starred_artists_artist_id ON starred_artists(artist_id);
CREATE INDEX idx_starred_artists_username ON starred_artists(username);

CREATE TABLE starred_albums (
    id BIGSERIAL PRIMARY KEY,
    album_id BIGINT NOT NULL REFERENCES albums(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(album_id, username)
);

CREATE INDEX idx_starred_albums_album_id ON starred_albums(album_id);
CREATE INDEX idx_starred_albums_username ON starred_albums(username);

--------------------------------------------------------------------------------
-- Players
--------------------------------------------------------------------------------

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

CREATE INDEX idx_players_username ON players(username);
CREATE INDEX idx_players_client_id ON players(client_id);

--------------------------------------------------------------------------------
-- Transcodings
--------------------------------------------------------------------------------

CREATE TABLE transcodings (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    source_format VARCHAR(50) NOT NULL,
    target_format VARCHAR(50) NOT NULL,
    step1_command VARCHAR(512),
    step2_command VARCHAR(512),
    is_default BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE player_transcodings (
    id BIGSERIAL PRIMARY KEY,
    player_id BIGINT NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    transcoding_id BIGINT NOT NULL REFERENCES transcodings(id) ON DELETE CASCADE,
    UNIQUE(player_id, transcoding_id)
);

CREATE INDEX idx_player_transcodings_player_id ON player_transcodings(player_id);

--------------------------------------------------------------------------------
-- Podcasts
--------------------------------------------------------------------------------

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

CREATE INDEX idx_podcast_episodes_channel_id ON podcast_episodes(channel_id);
CREATE INDEX idx_podcast_episodes_url ON podcast_episodes(url);

--------------------------------------------------------------------------------
-- Scan Jobs (worker state)
--------------------------------------------------------------------------------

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

CREATE INDEX idx_scan_jobs_status ON scan_jobs(status);
CREATE INDEX idx_scan_jobs_folder_id ON scan_jobs(media_folder_id);

--------------------------------------------------------------------------------
-- Sessions (modern web auth)
--------------------------------------------------------------------------------

CREATE TABLE sessions (
    id VARCHAR(255) PRIMARY KEY,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    data BYTEA,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_sessions_username ON sessions(username);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);

--------------------------------------------------------------------------------
-- Internet Radio
--------------------------------------------------------------------------------

CREATE TABLE internet_radio (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    stream_url VARCHAR(1024) NOT NULL,
    homepage_url VARCHAR(1024),
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    changed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

--------------------------------------------------------------------------------
-- Insert default roles (for reference)
--------------------------------------------------------------------------------

-- Roles are stored as strings in user_roles table
-- Standard roles: admin, download, upload, playlist, cover_art, comment, podcast, stream, settings, jukebox, share

--------------------------------------------------------------------------------
-- Insert default admin user (to be changed on first login)
--------------------------------------------------------------------------------

-- The bootstrap tooling will insert a default admin user
-- This is intentionally left empty for the baseline schema
