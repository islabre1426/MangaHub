package common

type UDPMessage struct {
	Type       string `json:"type"`
	MangaTitle string `json:"manga_title"`
	Chapter    int    `json:"chapter"`
}
