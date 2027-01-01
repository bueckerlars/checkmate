-- +goose Up
ALTER TABLE users ADD COLUMN onboarding TEXT NOT NULL DEFAULT ''; -- next step of the introduction, empty once it is done

-- +goose Down
ALTER TABLE users DROP COLUMN onboarding;
