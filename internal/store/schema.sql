-- The only account. The first visit sets its password.
CREATE TABLE IF NOT EXISTS account (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    password_hash BLOB    NOT NULL -- Empty means no password yet.
);
INSERT OR IGNORE INTO account VALUES (1, x'');

-- The key that signs the login tokens, made by Yore itself.
CREATE TABLE IF NOT EXISTS secret (
    id    INTEGER PRIMARY KEY CHECK (id = 1),
    value BLOB    NOT NULL
);

-- Refresh tokens that still work.
CREATE TABLE IF NOT EXISTS tokens (
    id      TEXT    PRIMARY KEY,
    expires INTEGER NOT NULL
);

-- A report is kept as a whole, so a new measurement type changes nothing here.
CREATE TABLE IF NOT EXISTS reports (
    month TEXT PRIMARY KEY, -- 2026-12
    data  TEXT NOT NULL     -- JSON.
);
