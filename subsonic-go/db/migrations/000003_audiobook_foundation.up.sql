-- +goose Up
-- +goose NO TRANSACTION

-- Audiobook Foundation Schema
-- Introduces book-first audiobook data model with:
--   - audiobook_series: first-class series browse object
--   - audiobooks: book-level identity (not album overloading)
--   - audiobook_chapters: chapter records/offsets per book
--   - audiobook_progress: per-user progress keyed to book identity
--   - media_files.audiobook_id: links media files to audiobooks
-- Version: 3
-- Date: 2026-04-17

--------------------------------------------------------------------------------
-- Audiobook Series (first-class browse object)
--------------------------------------------------------------------------------

CREATE TABLE audiobook_series (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(512) NOT NULL,
    description TEXT,
    book_count INTEGER NOT NULL DEFAULT 0,
    is_present BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(name)
);

CREATE INDEX idx_audiobook_series_name_trgm ON audiobook_series USING GIN(name gin_trgm_ops);
CREATE INDEX idx_audiobook_series_present ON audiobook_series(is_present);

--------------------------------------------------------------------------------
-- Audiobooks (book-first identity)
--
-- An audiobook is NOT an album with a label. It is a first-class book object
-- with its own identity, narrator, series membership, and chapter structure.
-- Media files (M4B, MP3 parts, FLAC tracks) link TO the audiobook via
-- media_files.audiobook_id, not the other way around.
--------------------------------------------------------------------------------

CREATE TABLE audiobooks (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(512) NOT NULL,
    author VARCHAR(512),
    narrator VARCHAR(512),
    series_id BIGINT REFERENCES audiobook_series(id) ON DELETE SET NULL,
    series_position VARCHAR(50),          -- allows "1", "1.5", "2a", "prequel" etc.
    description TEXT,
    cover_art_path VARCHAR(1024),
    duration_seconds INTEGER NOT NULL DEFAULT 0,
    file_count INTEGER NOT NULL DEFAULT 0,
    chapter_count INTEGER NOT NULL DEFAULT 0,
    year INTEGER,
    genre VARCHAR(255),
    format VARCHAR(50),                   -- "m4b", "mp3-multi", "flac"
    folder_id BIGINT REFERENCES media_folders(id),
    path VARCHAR(1024),                   -- root path of the audiobook
    is_present BOOLEAN NOT NULL DEFAULT TRUE,
    last_scanned_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audiobooks_series_id ON audiobooks(series_id);
CREATE INDEX idx_audiobooks_folder_id ON audiobooks(folder_id);
CREATE INDEX idx_audiobooks_present ON audiobooks(is_present);
CREATE INDEX idx_audiobooks_title_trgm ON audiobooks USING GIN(title gin_trgm_ops);
CREATE INDEX idx_audiobooks_author_trgm ON audiobooks USING GIN(author gin_trgm_ops);
CREATE INDEX idx_audiobooks_narrator_trgm ON audiobooks USING GIN(narrator gin_trgm_ops);
CREATE INDEX idx_audiobooks_path ON audiobooks(path);

--------------------------------------------------------------------------------
-- Audiobook Chapters
--
-- Chapter records map to either embedded chapters in a single M4B file
-- or individual files in a multi-file MP3/FLAC audiobook. Each chapter
-- optionally references a media_file for playback.
--------------------------------------------------------------------------------

CREATE TABLE audiobook_chapters (
    id BIGSERIAL PRIMARY KEY,
    audiobook_id BIGINT NOT NULL REFERENCES audiobooks(id) ON DELETE CASCADE,
    media_file_id BIGINT REFERENCES media_files(id) ON DELETE SET NULL,
    chapter_number INTEGER NOT NULL,
    title VARCHAR(512),
    start_offset_millis BIGINT NOT NULL DEFAULT 0,
    duration_millis BIGINT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(audiobook_id, chapter_number)
);

CREATE INDEX idx_audiobook_chapters_audiobook_id ON audiobook_chapters(audiobook_id);
CREATE INDEX idx_audiobook_chapters_media_file_id ON audiobook_chapters(media_file_id);

--------------------------------------------------------------------------------
-- Audiobook Progress (per-user, keyed to audiobook identity)
--
-- This is the AUTHORITATIVE progress substrate for audiobooks.
-- Generic bookmarks remain for compatibility but are NOT the source of truth
-- for audiobook playback position. Progress survives:
--   - Chapter boundaries (current_chapter_id tracks position)
--   - File changes (position is keyed to audiobook, not media_file)
--   - Multi-file audiobook parts (total_listened_millis accumulates)
--------------------------------------------------------------------------------

CREATE TABLE audiobook_progress (
    id BIGSERIAL PRIMARY KEY,
    audiobook_id BIGINT NOT NULL REFERENCES audiobooks(id) ON DELETE CASCADE,
    username VARCHAR(50) NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    current_chapter_id BIGINT REFERENCES audiobook_chapters(id) ON DELETE SET NULL,
    current_media_file_id BIGINT REFERENCES media_files(id) ON DELETE SET NULL,
    position_millis BIGINT NOT NULL DEFAULT 0,
    total_listened_millis BIGINT NOT NULL DEFAULT 0,
    is_finished BOOLEAN NOT NULL DEFAULT FALSE,
    last_played_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(audiobook_id, username)
);

CREATE INDEX idx_audiobook_progress_audiobook_id ON audiobook_progress(audiobook_id);
CREATE INDEX idx_audiobook_progress_username ON audiobook_progress(username);
CREATE INDEX idx_audiobook_progress_last_played ON audiobook_progress(username, last_played_at DESC NULLS LAST);

--------------------------------------------------------------------------------
-- Link media files to audiobooks
--------------------------------------------------------------------------------

ALTER TABLE media_files ADD COLUMN audiobook_id BIGINT REFERENCES audiobooks(id) ON DELETE SET NULL;
CREATE INDEX idx_media_files_audiobook_id ON media_files(audiobook_id);
