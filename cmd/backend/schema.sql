CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_library (
    user_id INTEGER NOT NULL,
    manga_id INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'plan-to-read'
        CHECK (status IN ('plan-to-read', 'reading', 'completed')),
    current_chapter INTEGER NOT NULL DEFAULT 0
        CHECK (current_chapter >= 0),
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version INTEGER NOT NULL DEFAULT 1
        CHECK (version >= 1),

    UNIQUE (user_id, manga_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_user_library_user_id ON user_library(user_id);

INSERT INTO users (username, password_hash) VALUES
('Alice', '$2a$10$ruV5p5opxBlPiu3fZ/klpePrReORXUgh7NEXfkk8Q/5RfcFR9O.Ya'),
('Bob', '$2a$10$AqnV9TPHB46RfPK6nUXNvuDMAs2OXkjIzbMS5ZaCu8nvUSL77K03O'),
('Charles', '$2a$10$Y3M11w.RFD.UXH9bjapd3.xvC/Ogx3oc.0nfj08SH7a2OwrXpkQTC');

INSERT INTO users (username, password_hash, role) VALUES
('Admin', '$2a$10$ZU3IyMylQeQUknvMwvgvo.mlnxWr.xfpWXuyTx5DYBt0auVVugxFu', 'admin');