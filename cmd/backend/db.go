package main

import (
	"database/sql"
	"fmt"
	"mangahub/cmd/lib"
	"time"
)

type BackendDB struct {
	*lib.DB
}

type User struct {
	ID           int
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}

func (b *BackendDB) InitBackendDB() error {
	if err := b.InitDB("backend", "./cmd/backend/schema.sql"); err != nil {
		return err
	}

	return nil
}

func (b *BackendDB) AddUser(username string, rawPassword string) error {
	hashedPassword, err := lib.HashPassword(rawPassword)
	if err != nil {
		return fmt.Errorf("Failed to hash password for %s: %v", username, err)
	}

	_, err = b.Conn.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", username, hashedPassword)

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
