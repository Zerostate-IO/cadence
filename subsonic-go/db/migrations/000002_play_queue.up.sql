-- +goose Up
-- +goose NO TRANSACTION

-- Add play_queues table for user play queue state
CREATE TABLE play_queues (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL REFERENCES users(username) ON DELETE CASCADE,
    current_media_id BIGINT,
    position_millis BIGINT NOT NULL DEFAULT 0,
    changed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    changed_by VARCHAR(255)
);

CREATE INDEX idx_play_queues_username ON play_queues(username);

-- Add play_queue_items table for individual items in a play queue
CREATE TABLE play_queue_items (
    id BIGSERIAL PRIMARY KEY,
    play_queue_id BIGINT NOT NULL REFERENCES play_queues(id) ON DELETE CASCADE,
    media_file_id BIGINT NOT NULL REFERENCES media_files(id) ON DELETE CASCADE,
    position INTEGER NOT NULL
);

CREATE INDEX idx_play_queue_items_play_queue_id ON play_queue_items(play_queue_id);
CREATE INDEX idx_play_queue_items_media_file_id ON play_queue_items(media_file_id);
