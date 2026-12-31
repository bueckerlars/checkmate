-- +goose Up
ALTER TABLE evaluations ADD COLUMN lead REAL NOT NULL DEFAULT 0; -- how much better the best move is than the second best

-- +goose Down
ALTER TABLE evaluations DROP COLUMN lead;
