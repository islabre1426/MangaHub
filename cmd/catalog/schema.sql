CREATE TABLE IF NOT EXISTS manga (
    id INT PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    author TEXT NOT NULL,
    genres TEXT NOT NULL,
    status TEXT NOT NULL,
    total_chapters INT NOT NULL,
    description TEXT NOT NULL
);