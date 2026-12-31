-- +goose Up
ALTER TABLE games ADD COLUMN start TEXT NOT NULL DEFAULT ''; -- first position as FEN, empty for the usual one
DROP INDEX games_to_analyse;
CREATE INDEX games_to_analyse ON games(id) WHERE analysed <= plies AND (result != '*' OR reason = 'imported');

-- +goose Down
DROP INDEX games_to_analyse;
CREATE INDEX games_to_analyse ON games(id) WHERE analysed <= plies AND result != '*';
ALTER TABLE games DROP COLUMN start;
