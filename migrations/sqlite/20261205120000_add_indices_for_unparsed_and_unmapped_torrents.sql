-- +goose Up
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS `imdb_torrent_idx_hash` ON `imdb_torrent` (`hash`);

CREATE INDEX IF NOT EXISTS `torrent_info_idx_unparsed` ON `torrent_info` (`created_at`) WHERE `t_title` != `parser_input`;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS `torrent_info_idx_unparsed`;

DROP INDEX IF EXISTS `imdb_torrent_idx_hash`;
-- +goose StatementEnd
