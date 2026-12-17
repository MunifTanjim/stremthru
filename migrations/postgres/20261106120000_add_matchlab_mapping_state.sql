-- +goose Up
ALTER TABLE torrent_info ADD COLUMN matchlab_mapped_at timestamptz;
ALTER TABLE torrent_info ADD COLUMN matchlab_file_revision bigint NOT NULL DEFAULT 0;
ALTER TABLE torrent_info ADD COLUMN matchlab_retry_at timestamptz;
ALTER TABLE torrent_info ADD COLUMN matchlab_parse_retry_at timestamptz;
-- The queue indexes are created by 20261129150000_matchlab_pending_indexes.

-- +goose Down
ALTER TABLE torrent_info DROP COLUMN matchlab_parse_retry_at;
ALTER TABLE torrent_info DROP COLUMN matchlab_retry_at;
ALTER TABLE torrent_info DROP COLUMN matchlab_file_revision;
ALTER TABLE torrent_info DROP COLUMN matchlab_mapped_at;
