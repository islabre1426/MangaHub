package common

type UDPMessage struct {
	Type    string `json:"type"`
	MangaID int64  `json:"manga_id"`
	Chapter int64  `json:"chapter"`
}
