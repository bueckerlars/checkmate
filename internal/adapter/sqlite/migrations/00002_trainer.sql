-- +goose Up
ALTER TABLE games ADD COLUMN trainer INTEGER NOT NULL DEFAULT 0; -- shows the analysis while the game runs

-- +goose Down
ALTER TABLE games DROP COLUMN trainer;
