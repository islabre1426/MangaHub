package db

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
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

type UserLibrary struct {
	UserID         int
	MangaID        int
	Status         string
	CurrentChapter int
	UpdatedAt      time.Time
	Version        int
}

func (b *BackendDB) InitBackendDB() error {
	if err := b.connect(); err != nil {
		return err
	}

	schema, err := os.ReadFile("./cmd/backend/schema.sql")
	if err != nil {
		return fmt.Errorf("Failed to read schema for backend database: %v", err)
	}

	if _, err := b.Conn.Exec(string(schema)); err != nil {
		return fmt.Errorf("Failed to execute schema for backend database: %v", err)
	}

	return nil
}

func (b *BackendDB) AddUser(username string, rawPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("Failed to hash password for %s: %v", username, err)
	}

	_, err = b.Conn.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", username, string(hashedPassword))

	if err != nil {
		return fmt.Errorf("Failed to register user %s: %v", username, err)
	}

	return nil
}

func (b *BackendDB) GetUser(username string) (*User, error) {
	var user User

	row := b.Conn.QueryRow("SELECT * FROM users WHERE username = ?", username)

	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("User %s does not exist in the database", username)
	}

	if err != nil {
		return nil, fmt.Errorf("Failed to get user %s from database: %v", username, err)
	}

	return &user, nil
}

func (b *BackendDB) AddMangaToLibrary(userId int64, mangaId int64) error {
	_, err := b.Conn.Exec("INSERT INTO user_library (user_id, manga_id) VALUES (?, ?)", userId, mangaId)
	if err != nil {
		return fmt.Errorf("Failed to add manga id %d to library for user id %d: %v", mangaId, userId, err)
	}

	return nil
}

func (b *BackendDB) GetLibraryEntry(userId int64, mangaId int) (*UserLibrary, error) {
	var library UserLibrary

	row := b.Conn.QueryRow("SELECT * FROM user_library WHERE user_id = ? AND manga_id = ?", userId, mangaId)

	err := row.Scan(&library.UserID, &library.MangaID, &library.Status, &library.CurrentChapter, &library.UpdatedAt, &library.Version)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Library entry (user_id = %d, manga_id = %d) not found", userId, mangaId)
	}

	if err != nil {
		return nil, fmt.Errorf("Failed to get library entry (user_id = %d, manga_id = %d): %v", userId, mangaId, err)
	}

	return &library, nil
}

func (b *BackendDB) GetLibraryEntriesOfUser(userId int64) ([]*UserLibrary, error) {
	var library []*UserLibrary

	rows, err := b.Conn.Query("SELECT * FROM user_library WHERE user_id = ?", userId)
	if err != nil {
		return nil, fmt.Errorf("Failed to get library for user id %d: %v", userId, err)
	}

	for rows.Next() {
		var lib UserLibrary

		err := rows.Scan(&lib.UserID, &lib.MangaID, &lib.Status, &lib.CurrentChapter, &lib.UpdatedAt, &lib.Version)

		if err != nil {
			return nil, fmt.Errorf("Failed to get library data for user id %d: %v", userId, err)
		}

		library = append(library, &lib)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Failed to get all library data for user id %d: %v", userId, err)
	}

	return library, nil
}

func (b *BackendDB) UpdateMangaReadingStatus(userId int64, mangaId int, status string) (*int, error) {
	library, err := b.GetLibraryEntry(userId, mangaId)
	if err != nil {
		return nil, err
	}

	newVersion := library.Version + 1
	currentTime := time.Now()

	_, err = b.Conn.Exec("UPDATE user_library SET status = ?, updated_at = ?, version = ? WHERE user_id = ? AND manga_id = ?", status, currentTime, newVersion, userId, mangaId)
	if err != nil {
		return nil, fmt.Errorf("Failed to update status for library entry (user_id = %d, manga_id = %d): %v", userId, mangaId, err)
	}

	return &newVersion, nil
}

func (b *BackendDB) UpdateMangaReadingProgress(userId int64, mangaId int, currentChapter int) (*int, error) {
	library, err := b.GetLibraryEntry(userId, mangaId)
	if err != nil {
		return nil, err
	}

	newVersion := library.Version + 1
	currentTime := time.Now()

	_, err = b.Conn.Exec("UPDATE user_library SET current_chapter = ?, updated_at = ?, version = ? WHERE user_id = ? AND manga_id = ?", currentChapter, currentTime, newVersion, userId, mangaId)
	if err != nil {
		return nil, fmt.Errorf("Failed to update current chapter for library entry (user_id = %d, manga_id = %d): %v", userId, mangaId, err)
	}

	return &newVersion, nil
}

func (b *BackendDB) connect() error {
	if b.Conn != nil {
		return fmt.Errorf("Connection already exists for backend database. Skipping.")
	}

	conn, err := sql.Open("sqlite3", "backend.db?_foreign_keys=true")
	if err != nil {
		return fmt.Errorf("Failed to open backend database: %v", err)
	}

	b.Conn = conn

	return nil
}
