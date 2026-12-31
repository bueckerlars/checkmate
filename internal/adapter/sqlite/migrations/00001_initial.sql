-- +goose Up
CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT NOT NULL UNIQUE COLLATE NOCASE, -- ~id for deleted users, which nobody can choose
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('admin', 'inviter', 'user')),
    blocked       INTEGER NOT NULL DEFAULT 0,
    deleted       INTEGER NOT NULL DEFAULT 0, -- the row stays for the games of others
    invited_by    INTEGER REFERENCES users(id),
    rating        INTEGER NOT NULL,
    rated_games   INTEGER NOT NULL DEFAULT 0,
    muted         TEXT NOT NULL DEFAULT '', -- kinds of notifications, separated by commas
    ntfy_topic    TEXT NOT NULL DEFAULT '', -- secret, empty while ntfy is off
    ntfy_locale   TEXT NOT NULL DEFAULT '',
    token_version INTEGER NOT NULL DEFAULT 1,
    created_at    INTEGER NOT NULL DEFAULT (unixepoch())
);

-- Invite and reset tokens are stored as SHA-256 hashes.
CREATE TABLE invites (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    token_hash TEXT NOT NULL UNIQUE,
    created_by INTEGER NOT NULL REFERENCES users(id),
    expires_at INTEGER NOT NULL,
    uses       INTEGER NOT NULL -- registrations that are left
);

CREATE TABLE password_resets (
    token_hash TEXT PRIMARY KEY,
    user_id    INTEGER NOT NULL UNIQUE REFERENCES users(id),
    expires_at INTEGER NOT NULL
);

CREATE TABLE passkeys (
    id            INTEGER PRIMARY KEY,
    user_id       INTEGER NOT NULL REFERENCES users(id),
    name          TEXT NOT NULL,
    credential_id BLOB NOT NULL UNIQUE,
    credential    BLOB NOT NULL, -- JSON of the webauthn adapter
    created_at    INTEGER NOT NULL
);
CREATE INDEX passkeys_user ON passkeys(user_id);

-- Sessions to list as devices. This table does not decide who is logged in: that is up to
-- the signed token, users.token_version and revoked_sessions.
CREATE TABLE sessions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT, -- never reused, so an outdated list cannot log out a newer device
    user_id    INTEGER NOT NULL REFERENCES users(id),
    token_id   TEXT NOT NULL UNIQUE,
    user_agent TEXT NOT NULL,
    last_used  INTEGER NOT NULL, -- to the hour
    expires_at INTEGER NOT NULL
);
CREATE INDEX sessions_user ON sessions(user_id);

-- Sessions that were logged out before they expired.
CREATE TABLE revoked_sessions (
    id         TEXT PRIMARY KEY,
    expires_at INTEGER NOT NULL
);

-- Where a browser gets push notifications. It ends with the session that switched them on.
CREATE TABLE push_subscriptions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT, -- never reused, so a late "gone" cannot delete a newer one
    user_id    INTEGER NOT NULL REFERENCES users(id),
    session_id TEXT NOT NULL UNIQUE, -- sessions.token_id, but the session need not be listed there
    expires_at INTEGER NOT NULL,     -- of the session
    endpoint   TEXT NOT NULL UNIQUE,
    public_key BLOB NOT NULL,
    auth       BLOB NOT NULL,
    locale     TEXT NOT NULL
);
CREATE INDEX push_subscriptions_user ON push_subscriptions(user_id);

-- One row per pair, whoever asked first.
CREATE TABLE friendships (
    from_id    INTEGER NOT NULL REFERENCES users(id),
    to_id      INTEGER NOT NULL REFERENCES users(id),
    accepted   INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (from_id, to_id)
);
CREATE UNIQUE INDEX friendships_pair ON friendships(min(from_id, to_id), max(from_id, to_id));
CREATE INDEX friendships_to ON friendships(to_id);

CREATE TABLE challenges (
    id         INTEGER PRIMARY KEY AUTOINCREMENT, -- never reused, so an outdated page cannot accept another one
    from_id    INTEGER NOT NULL REFERENCES users(id),
    to_id      INTEGER NOT NULL REFERENCES users(id),
    color      TEXT NOT NULL, -- of whoever sent it, empty for random
    initial    INTEGER NOT NULL, -- seconds, 0 for no limit
    increment  INTEGER NOT NULL,
    rated      INTEGER NOT NULL,
    expires_at INTEGER NOT NULL
);
CREATE INDEX challenges_from ON challenges(from_id);
CREATE INDEX challenges_to ON challenges(to_id);

CREATE TABLE games (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    white_id     INTEGER REFERENCES users(id), -- NULL for Stockfish
    black_id     INTEGER REFERENCES users(id),
    engine_elo   INTEGER NOT NULL, -- 0 between two people
    initial      INTEGER NOT NULL,
    increment    INTEGER NOT NULL,
    rated        INTEGER NOT NULL,
    moves        TEXT NOT NULL DEFAULT '', -- such as "e2e4 e7e5"
    plies        INTEGER NOT NULL DEFAULT 0,
    white_ms     INTEGER NOT NULL, -- left when the turn began
    black_ms     INTEGER NOT NULL,
    turn_at      INTEGER NOT NULL, -- in milliseconds
    offer        TEXT NOT NULL DEFAULT '', -- the color that offers a draw
    white_offer  INTEGER NOT NULL,
    black_offer  INTEGER NOT NULL,
    result       TEXT NOT NULL DEFAULT '', -- empty while it runs
    reason       TEXT NOT NULL DEFAULT '',
    white_rating INTEGER NOT NULL,
    black_rating INTEGER NOT NULL,
    white_change INTEGER NOT NULL DEFAULT 0,
    black_change INTEGER NOT NULL DEFAULT 0,
    created_at   INTEGER NOT NULL,
    ended_at     INTEGER NOT NULL DEFAULT 0,
    analysed     INTEGER NOT NULL DEFAULT 0 -- positions that have an evaluation
);
CREATE INDEX games_white ON games(white_id, ended_at);
CREATE INDEX games_black ON games(black_id, ended_at);
CREATE INDEX games_running ON games(id) WHERE result = '';
CREATE INDEX games_to_analyse ON games(id) WHERE analysed <= plies AND result != '*';

-- From White's view, after so many moves.
CREATE TABLE evaluations (
    game_id INTEGER NOT NULL REFERENCES games(id),
    ply     INTEGER NOT NULL,
    cp      INTEGER NOT NULL,
    mate    INTEGER NOT NULL,
    best    TEXT NOT NULL,
    PRIMARY KEY (game_id, ply)
) WITHOUT ROWID;

CREATE TABLE messages (
    id         INTEGER PRIMARY KEY,
    game_id    INTEGER NOT NULL REFERENCES games(id),
    user_id    INTEGER NOT NULL REFERENCES users(id),
    ply        INTEGER NOT NULL, -- moves on the board that the author was looking at
    text       TEXT NOT NULL,
    created_at INTEGER NOT NULL
);
CREATE INDEX messages_game ON messages(game_id);

-- +goose Down
DROP TABLE messages;
DROP TABLE evaluations;
DROP TABLE games;
DROP TABLE challenges;
DROP TABLE friendships;
DROP TABLE push_subscriptions;
DROP TABLE revoked_sessions;
DROP TABLE sessions;
DROP TABLE passkeys;
DROP TABLE password_resets;
DROP TABLE invites;
DROP TABLE users;
DROP TABLE settings;
