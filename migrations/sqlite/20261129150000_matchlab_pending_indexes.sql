-- The MatchLab mapping queue indexes, in their final form, as on Postgres.
-- This migration replaces the earlier index migrations (20261123190000,
-- 20261129120000) and brings a database from any of their states to the same
-- result: predicates of IS NULL tests only, and no full (parser_version, hash)
-- index.

-- +goose Up
CREATE INDEX IF NOT EXISTS idx_torrent_info_matchlab_pending_unmapped ON torrent_info (parser_version, hash)
  WHERE matchlab_mapped_at IS NULL AND matchlab_retry_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_torrent_info_matchlab_pending_retry ON torrent_info (parser_version, matchlab_retry_at)
  WHERE matchlab_mapped_at IS NULL AND matchlab_retry_at IS NOT NULL;
-- Queue indexes of the earlier migrations, where a database still has them.
DROP INDEX IF EXISTS idx_torrent_info_matchlab_pending_fresh;
DROP INDEX IF EXISTS idx_torrent_info_matchlab_pending;
DROP INDEX IF EXISTS idx_torrent_info_matchlab_parser_version;

-- +goose Down
DROP INDEX IF EXISTS idx_torrent_info_matchlab_pending_retry;
DROP INDEX IF EXISTS idx_torrent_info_matchlab_pending_unmapped;
