package common

type TCPProgressMessage struct {
	Type    string `json:"type"`
	MangaID int64  `json:"manga_id"`
	Chapter int    `json:"chapter,omitempty"`
	Status  string `json:"status,omitempty"`
	Version int    `json:"version"`
}

type TCPAuthMessage struct {
	Username string `json:"username"`
}
