-- +goose Up
-- +goose StatementBegin
ALTER TABLE "public"."torznab_indexer"
  ADD COLUMN "feed_only" boolean NOT NULL DEFAULT false;
-- +goose StatementEnd

-- Keep indexers that were feed-only (disabled with feed scraping) yellow.
-- +goose StatementBegin
UPDATE "public"."torznab_indexer" SET "feed_only" = true WHERE "disabled" AND "scrape_feed";
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "public"."torznab_indexer"
  DROP COLUMN "feed_only";
-- +goose StatementEnd
