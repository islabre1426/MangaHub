package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync/atomic"

	pb "mangahub/cmd/catalog/gen"

	_ "github.com/mattn/go-sqlite3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
		return status.Error(codes.Internal, "Failed to read schema for catalog database: "+err.Error())
	}

	if _, err := m.Conn.Exec(string(schema)); err != nil {
		return status.Error(codes.Internal, "Failed to execute schema for catalog database: "+err.Error())
	}

	// Check for existing manga
	var columnCounts int

	err = m.Conn.QueryRow("SELECT COUNT(*) FROM manga").Scan(&columnCounts)
	if err != nil {
		return status.Error(codes.Internal, "Failed to count existing mangas: "+err.Error())
	}

	// Manga table is empty -> Populate from seed files
	if columnCounts == 0 {
		var mangas []*pb.Manga

		seedFile, err := os.ReadFile("./cmd/catalog/catalog.json")
		if err != nil {
			return status.Error(codes.Internal, "Failed to read seed file for catalog database: "+err.Error())
		}

		if err := json.Unmarshal(seedFile, &mangas); err != nil {
			return status.Error(codes.Internal, "Failed to decode seed data for catalog database: "+err.Error())
		}

		for _, manga := range mangas {
			_, err := m.Conn.Exec(
				"INSERT INTO manga (id, title, author, genres, status, total_chapters, description) VALUES (?, ?, ?, ?, ?, ?, ?)",
				manga.Id, manga.Title, manga.Author, manga.Genres, manga.Status, manga.TotalChapters, manga.Description,
			)

			if err != nil {
				return status.Error(codes.Internal, "Failed to insert data to catalog database: "+err.Error())
			}
		}
	}

	return nil
}

func (m *MangaCatalogServer) GetManga(ctx context.Context, req *pb.GetMangaRequest) (*pb.Manga, error) {
	id := req.GetId()

	if id < 1 {
		return nil, status.Error(codes.InvalidArgument, "id must be a positive number")
	}

	var manga pb.Manga

	row := m.Conn.QueryRowContext(ctx, "SELECT * FROM manga WHERE id = ?", id)
	err := row.Scan(&manga.Id, &manga.Title, &manga.Author, &manga.Genres, &manga.Status, &manga.TotalChapters, &manga.Description)

	if err == sql.ErrNoRows {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("Manga id %d not found", id))
	}

	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to get manga id %d: %v", id, err))
	}

	return &manga, nil
}

func (m *MangaCatalogServer) SearchManga(ctx context.Context, req *pb.SearchMangaRequest) (*pb.MangaList, error) {
	query := req.GetTitleQuery()
	page := req.GetPage()
	pageSize := req.GetPageSize()

	if page < 1 {
		return nil, status.Error(codes.InvalidArgument, "page must be a positive number")
	}

	if pageSize < 1 {
		return nil, status.Error(codes.InvalidArgument, "page_size must be a positive number")
	}

	query = strings.ReplaceAll(query, "!", "!!")
	query = strings.ReplaceAll(query, "%", "!%")
	query = strings.ReplaceAll(query, "_", "!_")

	sqlQuery := "SELECT * FROM manga "

	if query != "" {
		sqlQuery += "WHERE title LIKE CONCAT('%', ?, '%') ESCAPE '!' "
	}

	sqlQuery += "LIMIT ? OFFSET ?"

	offset := (page - 1) * pageSize

	var rows *sql.Rows
	var err error

	if query == "" {
		rows, err = m.Conn.QueryContext(ctx, sqlQuery, pageSize, offset)
	} else {
		rows, err = m.Conn.QueryContext(ctx, sqlQuery, query, pageSize, offset)
	}

	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to get manga with query \"%s\": %v", query, err))
	}

	var mangaList pb.MangaList

	for rows.Next() {
		var manga pb.Manga

		err = rows.Scan(&manga.Id, &manga.Title, &manga.Author, &manga.Genres, &manga.Status, &manga.TotalChapters, &manga.Description)

		if err != nil {
			return nil, status.Error(codes.Internal, "Failed to get manga data: "+err.Error())
		}

		mangaList.Mangas = append(mangaList.Mangas, &manga)
	}

	if err := rows.Err(); err != nil {
		return nil, status.Error(codes.Internal, "Failed to get all manga data: "+err.Error())
	}

	err = m.Conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM manga").Scan(&mangaList.Total)

	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to count manga: "+err.Error())
	}

	return &mangaList, nil
}

func (m *MangaCatalogServer) UpdateChapters(ctx context.Context, req *pb.UpdateChaptersRequest) (*pb.UpdateChaptersResponse, error) {
	id := req.GetMangaId()

	if id < 1 {
		return nil, status.Error(codes.InvalidArgument, "id must be a positive number")
	}

	manga, err := m.GetManga(ctx, &pb.GetMangaRequest{Id: id})
	if err != nil {
		return nil, err
	}

	newChapter := manga.TotalChapters + 1

	result, err := m.Conn.ExecContext(ctx, "UPDATE manga SET total_chapters = ? WHERE id = ?", newChapter, id)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to update chapters for manga id %d: %v", id, err))
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("Failed to check affected data for manga id %d: %v", id, err))
	}

	if affectedRows < 1 {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("Manga id %d not found", id))
	}

	return &pb.UpdateChaptersResponse{NewChapter: newChapter}, nil
}

func (m *MangaCatalogServer) Ping(_ context.Context, _ *pb.Empty) (*pb.Empty, error) {
	return &pb.Empty{}, nil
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
