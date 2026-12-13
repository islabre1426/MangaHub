package common

import "time"

type ChatMessage struct {
	Type      string    `json:"type"`
	Room      string    `json:"room"`
	Username  string    `json:"username"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
}
