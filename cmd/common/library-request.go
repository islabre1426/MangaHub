package common

type SaveReadingStatusRequest struct {
	Status string `json:"status"`
}

type SaveReadingProgressRequest struct {
	CurrentChapter int `json:"current_chapter"`
}
