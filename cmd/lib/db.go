package lib

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	Conn *sql.DB
}

func (db *DB) InitDB(name string, schemaFile string) error {
	if err := db.connect(name); err != nil {
		return err
	}

	db.Conn.SetMaxOpenConns(1)

	raw, err := os.ReadFile(schemaFile)
	if err != nil {
		return fmt.Errorf("Failed to read %s: %v", schemaFile, err)
	}

	schema := string(raw)

	if _, err = db.Conn.Exec(schema); err != nil {
		return fmt.Errorf("Failed to execute %s: %v", schemaFile, err)
	}

	return nil
}

func (db *DB) connect(name string) error {
	if db.Conn != nil {
		return fmt.Errorf("Connection to %s already exists", name)
	}

	dbName := name + ".db"

	conn, err := sql.Open("sqlite3", dbName)
	if err != nil {
		return fmt.Errorf("Failed to open connection to %s: %v", dbName, err)
	}

	db.Conn = conn

	return nil
}

func (db *DB) Close(name string) error {
	dbName := name + ".db"

	if db.Conn == nil {
		return fmt.Errorf("No connection to %s exists", dbName)
	}

	if err := db.Conn.Close(); err != nil {
		return fmt.Errorf("Failed to close connection to %s: %v", dbName, err)
	}

	return nil
}
