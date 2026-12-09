-- Counts MatchLab no-matches in a row, so their retries back off.
-- +goose Up
-- +goose StatementBegin
ALTER TABLE "public"."torrent_info"
  ADD COLUMN "matchlab_retry_count" integer NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE "public"."torrent_info"
  DROP COLUMN "matchlab_retry_count";
-- +goose StatementEnd
