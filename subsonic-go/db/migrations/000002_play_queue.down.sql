-- +goose Down
-- +goose NO TRANSACTION

DROP TABLE IF EXISTS play_queue_items;
DROP TABLE IF EXISTS play_queues;
