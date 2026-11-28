ATTACH DATABASE 'catalog.db' AS catalog;

CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_library (
    user_id INTEGER UNIQUE NOT NULL,
    manga_id INTEGER UNIQUE NOT NULL,
    status TEXT NOT NULL,
    current_chapter INTEGER NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version INTEGER NOT NULL DEFAULT 1,

    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (manga_id) REFERENCES catalog.manga(id)
);

CREATE TRIGGER IF NOT EXISTS check_current_chapter_on_update
BEFORE UPDATE OF current_chapter ON user_library
BEGIN
    SELECT CASE
    WHEN NEW.current_chapter > (SELECT total_chapters FROM catalog.manga WHERE id = NEW.manga_id)
    THEN RAISE(ABORT, 'current_chapter exceeds total_chapters')
    END;
END;