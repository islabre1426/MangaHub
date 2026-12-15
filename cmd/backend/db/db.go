package db

import (
	"database/sql"
	"errors"
	"fmt"
	"mangahub/cmd/common"
	"os"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrLibraryNotFound = errors.New("library entry not found")
	ErrUserExists      = errors.New("username already exists")
)

type BackendDB struct {
	Conn *sql.DB
}

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
}

func (b *BackendDB) InitBackendDB() error {
	if err := b.connect(); err != nil {
		return err
	}

	schemaPath := os.Getenv("BACKEND_SCHEMA_PATH")
	if schemaPath == "" {
		schemaPath = "./cmd/backend/schema.sql"
	}

	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("failed to read schema for backend database: %v", err)
	}

	if _, err := b.Conn.Exec(string(schema)); err != nil {
		return fmt.Errorf("failed to execute schema for backend database: %v", err)
	}

	return nil
}

func (b *BackendDB) AddUser(username string, rawPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password for %s: %v", username, err)
	}

	_, err = b.Conn.Exec(
		"INSERT INTO users (username, password_hash) VALUES (?, ?)",
		username,
		string(hashedPassword),
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return fmt.Errorf("%w: %s", ErrUserExists, username)
		}
		return fmt.Errorf("failed to register user %s: %v", username, err)
	}

	return nil
}

func (b *BackendDB) GetUser(username string) (*User, error) {
	var user User

	row := b.Conn.QueryRow(
		"SELECT id, username, password_hash, role, created_at FROM users WHERE username = ?",
		username,
	)
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", ErrUserNotFound, username)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user %s from database: %v", username, err)
	}

	return &user, nil
}

func (b *BackendDB) AddMangaToLibrary(userID int64, mangaID int64) error {
	_, err := b.Conn.Exec(
		"INSERT INTO user_library (user_id, manga_id) VALUES (?, ?)",
		userID,
		mangaID,
	)
	if err != nil {
		return fmt.Errorf("failed to add manga id %d to library for user id %d: %v", mangaID, userID, err)
	}

	return nil
}

func (b *BackendDB) GetLibraryEntry(userID int64, mangaID int) (*common.UserLibrary, error) {
	var library common.UserLibrary

	row := b.Conn.QueryRow(
		"SELECT user_id, manga_id, status, current_chapter, updated_at, version FROM user_library WHERE user_id = ? AND manga_id = ?",
		userID,
		mangaID,
	)
	err := row.Scan(
		&library.UserID,
		&library.MangaID,
		&library.Status,
		&library.CurrentChapter,
		&library.UpdatedAt,
		&library.Version,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: (user_id=%d, manga_id=%d)", ErrLibraryNotFound, userID, mangaID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get library entry (user_id=%d, manga_id=%d): %v", userID, mangaID, err)
	}

	return &library, nil
}

func (b *BackendDB) GetLibraryEntriesOfUser(userID int64) ([]*common.UserLibrary, error) {
	rows, err := b.Conn.Query(
		"SELECT user_id, manga_id, status, current_chapter, updated_at, version FROM user_library WHERE user_id = ?",
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get library for user id %d: %v", userID, err)
	}
	defer rows.Close()

	library := make([]*common.UserLibrary, 0)
	for rows.Next() {
		var lib common.UserLibrary
		if err := rows.Scan(
			&lib.UserID,
			&lib.MangaID,
			&lib.Status,
			&lib.CurrentChapter,
			&lib.UpdatedAt,
			&lib.Version,
		); err != nil {
			return nil, fmt.Errorf("failed to scan library data for user id %d: %v", userID, err)
		}
		library = append(library, &lib)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate library data for user id %d: %v", userID, err)
	}

	return library, nil
}

func (b *BackendDB) UpdateMangaReadingStatus(userID int64, mangaID int, status string) (*int, error) {
	current, err := b.GetLibraryEntry(userID, mangaID)
	if err != nil {
		return nil, err
	}

	newVersion := current.Version + 1
	now := time.Now().UTC().Format("2006-01-02 15:04:05")

	res, err := b.Conn.Exec(
		"UPDATE user_library SET status = ?, updated_at = ?, version = ? WHERE user_id = ? AND manga_id = ? AND version = ?",
		status,
		now,
		newVersion,
		userID,
		mangaID,
		current.Version,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update status for library entry (user_id=%d, manga_id=%d): %v", userID, mangaID, err)
	}
	if rowsAffected, err := res.RowsAffected(); err == nil && rowsAffected == 0 {
		return nil, fmt.Errorf("stale update rejected for library entry (user_id=%d, manga_id=%d)", userID, mangaID)
	}

	return &newVersion, nil
}

func (b *BackendDB) UpdateMangaReadingProgress(userID int64, mangaID int, currentChapter int) (*int, error) {
	current, err := b.GetLibraryEntry(userID, mangaID)
	if err != nil {
		return nil, err
	}

	newVersion := current.Version + 1
	now := time.Now().UTC().Format("2006-01-02 15:04:05")

	res, err := b.Conn.Exec(
		"UPDATE user_library SET current_chapter = ?, updated_at = ?, version = ? WHERE user_id = ? AND manga_id = ? AND version = ?",
		currentChapter,
		now,
		newVersion,
		userID,
		mangaID,
		current.Version,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update current chapter for library entry (user_id=%d, manga_id=%d): %v", userID, mangaID, err)
	}
	if rowsAffected, err := res.RowsAffected(); err == nil && rowsAffected == 0 {
		return nil, fmt.Errorf("stale update rejected for library entry (user_id=%d, manga_id=%d)", userID, mangaID)
	}

	return &newVersion, nil
}

func (b *BackendDB) connect() error {
	if b.Conn != nil {
		return fmt.Errorf("connection already exists for backend database")
	}

	dbPath := os.Getenv("BACKEND_DB_PATH")
	if dbPath == "" {
		dbPath = "backend.db"
	}

	dsn := dbPath + "?_foreign_keys=true&_journal_mode=WAL&_busy_timeout=5000"
	conn, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return fmt.Errorf("failed to open backend database: %v", err)
	}

	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return fmt.Errorf("failed to ping backend database: %v", err)
	}

	b.Conn = conn
	return nil
}
