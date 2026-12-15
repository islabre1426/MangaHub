package common

import "time"

type ChatMessage struct {
	Type      string    `json:"type,omitempty"`
	Room      string    `json:"room"`
	Username  string    `json:"username,omitempty"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp,omitempty"`
}
