-- +goose Up
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS "job_queue_idx_pending" ON "job_queue" ("name", "priority" DESC, "cat") WHERE "status" NOT IN ('processing', 'done', 'dead');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS "job_queue_idx_pending";
-- +goose StatementEnd
