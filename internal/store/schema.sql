-- The only account. The first visit sets its password.
CREATE TABLE IF NOT EXISTS account (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    password_hash BLOB    NOT NULL -- Empty means no password yet.
);
INSERT OR IGNORE INTO account VALUES (1, x'');

-- A report is kept as a whole, so a new measurement type changes nothing here.
CREATE TABLE IF NOT EXISTS reports (
    month TEXT PRIMARY KEY, -- 2026-12
    data  TEXT NOT NULL     -- JSON.
);
