ATTACH DATABASE 'catalog.db' AS catalog;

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
    status TEXT NOT NULL DEFAULT 'plan-to-read',
    current_chapter INTEGER NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    version INTEGER NOT NULL DEFAULT 1,

    UNIQUE (user_id, manga_id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (manga_id) REFERENCES manga(id)
);

CREATE TRIGGER IF NOT EXISTS check_current_chapter_on_update
BEFORE UPDATE OF current_chapter ON user_library
BEGIN
    SELECT CASE
    WHEN NEW.current_chapter > (SELECT total_chapters FROM manga WHERE manga.id = NEW.manga_id)
    THEN RAISE(ABORT, 'current_chapter exceeds total_chapters')
    END;
END;