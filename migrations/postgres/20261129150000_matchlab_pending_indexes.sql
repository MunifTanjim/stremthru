-- +goose NO TRANSACTION
-- The MatchLab mapping queue indexes, in their final form. This migration
-- replaces the earlier index migrations (20261123190000, 20261129120000) and
-- brings a database from any of their states to the same result:
--
-- * Predicates use IS NULL tests only. Postgres must prove a partial index's
--   predicate from the query; with t_title = parser_input in it, some
--   databases never used the index and walked the whole table instead.
--   t_title = parser_input stays in the queue query as a filter.
-- * No full (parser_version, hash) index: it let Postgres walk every parsed
--   torrent in hash order to find the few pending ones.
--
-- CONCURRENTLY keeps the table writable while a large table is indexed.

-- +goose Up

-- An interrupted CREATE or REINDEX INDEX CONCURRENTLY leaves an invalid
-- index behind (e.g. *_ccnew, *_ccnew1, *_ccold). Postgres never reads it
-- but may keep writing to it, and CREATE INDEX IF NOT EXISTS would skip a
-- same-named invalid index. Invalid indexes are dropped first; dropping one
-- only touches the catalog, so the brief table lock is not held for long.
-- +goose StatementBegin
DO $$
DECLARE
  leftover regclass;
BEGIN
  FOR leftover IN
    SELECT i.indexrelid::regclass FROM pg_index i
    JOIN pg_class c ON c.oid = i.indexrelid
    WHERE i.indrelid = 'torrent_info'::regclass AND NOT i.indisvalid
      AND c.relname LIKE 'idx\_torrent\_info\_matchlab\_%'
  LOOP
    EXECUTE format('DROP INDEX IF EXISTS %s', leftover);
  END LOOP;
END
$$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_torrent_info_matchlab_pending_unmapped ON torrent_info (parser_version, hash)
  WHERE matchlab_mapped_at IS NULL AND matchlab_retry_at IS NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_torrent_info_matchlab_pending_retry ON torrent_info (parser_version, matchlab_retry_at)
  WHERE matchlab_mapped_at IS NULL AND matchlab_retry_at IS NOT NULL;

-- Queue indexes of the earlier migrations, where a database still has them.
DROP INDEX CONCURRENTLY IF EXISTS idx_torrent_info_matchlab_pending_fresh;
DROP INDEX CONCURRENTLY IF EXISTS idx_torrent_info_matchlab_pending;
DROP INDEX CONCURRENTLY IF EXISTS idx_torrent_info_matchlab_parser_version;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_torrent_info_matchlab_pending_retry;
DROP INDEX CONCURRENTLY IF EXISTS idx_torrent_info_matchlab_pending_unmapped;
