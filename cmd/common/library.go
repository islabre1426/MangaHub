package common

import "time"

type UserLibrary struct {
	UserID         int64     `json:"user_id"`
	MangaID        int64     `json:"manga_id"`
	Status         string    `json:"status"`
	CurrentChapter int       `json:"current_chapter"`
	UpdatedAt      time.Time `json:"updated_at"`
	Version        int       `json:"version"`
}

type SaveReadingProgressRequest struct {
	CurrentChapter int    `json:"current_chapter"`
	Status         string `json:"status,omitempty"`
}
