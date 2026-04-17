-- +goose Down
-- +goose NO TRANSACTION

-- Reverse audiobook foundation schema

ALTER TABLE media_files DROP COLUMN IF EXISTS audiobook_id;

DROP TABLE IF EXISTS audiobook_progress;
DROP TABLE IF EXISTS audiobook_chapters;
DROP TABLE IF EXISTS audiobooks;
DROP TABLE IF EXISTS audiobook_series;
