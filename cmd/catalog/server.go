package main

import (
	"database/sql"
	"fmt"
	"os"
	"sync/atomic"

	pb "mangahub/cmd/catalog/gen"

	_ "github.com/mattn/go-sqlite3"
)

type MangaCatalogServer struct {
	pb.UnimplementedMangaCatalogServer
	calls atomic.Int32
	Conn  *sql.DB
}

func (m *MangaCatalogServer) InitCatalogDB() error {
	if err := m.connect(); err != nil {
		return err
	}

	schema, err := os.ReadFile("./cmd/catalog/schema.sql")
	if err != nil {
		return fmt.Errorf("Failed to read schema for backend database: %v", err)
	}

	if _, err := m.Conn.Exec(string(schema)); err != nil {
		return fmt.Errorf("Failed to execute schema for backend database: %v", err)
	}

	return nil
}

func (m *MangaCatalogServer) connect() error {
	if m.Conn != nil {
		return fmt.Errorf("Connection already exists for catalog database. Skipping.")
	}

	conn, err := sql.Open("sqlite3", "catalog.db")
	if err != nil {
		return fmt.Errorf("Failed to open backend database: %v", err)
	}

	m.Conn = conn

	return nil
}
