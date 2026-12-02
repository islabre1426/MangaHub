package main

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
	ID           int
	Username     string
	PasswordHash string
	CreatedAt    time.Time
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

	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("User %s does not exist in the database", username)
	}

	if err != nil {
		return nil, fmt.Errorf("Failed to get user %s from database: %v", username, err)
	}

	return &user, nil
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
