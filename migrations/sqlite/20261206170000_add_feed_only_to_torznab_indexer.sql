-- +goose Up
-- +goose StatementBegin
ALTER TABLE `torznab_indexer`
  ADD COLUMN `feed_only` bool NOT NULL DEFAULT false;
-- +goose StatementEnd

-- Keep indexers that were feed-only (disabled with feed scraping) yellow.
-- +goose StatementBegin
UPDATE `torznab_indexer` SET `feed_only` = true WHERE `disabled` AND `scrape_feed`;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE `torznab_indexer`
  DROP COLUMN `feed_only`;
-- +goose StatementEnd
