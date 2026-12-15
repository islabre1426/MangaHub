package endpoints

import (
	"encoding/json"
	"log"
	"mangahub/cmd/common"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	writeTimeout   = 3 * time.Second
	maxMessageSize = 4096
)

type Client struct {
	conn      *websocket.Conn
	send      chan []byte
	closeOnce sync.Once

	username string
	room     string
}

func (c *Client) closeSend() {
	c.closeOnce.Do(func() {
		close(c.send)
	})
}

func (c *Client) writePump() {
	for payload := range c.send {
		if err := c.conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
			log.Printf("Write deadline error for %s: %v", c.username, err)
			return
		}

		if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
			log.Printf("Write failed for %s: %v", c.username, err)
			return
		}
	}
}

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan *common.ChatMessage
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *common.ChatMessage),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("Registered %s in room %q (total=%d)", client.username, client.room, len(h.clients))

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.closeSend()
				log.Printf("Unregistered %s (total=%d)", client.username, len(h.clients))
			}

		case outgoing := <-h.broadcast:
			encoded, err := json.Marshal(outgoing)
			if err != nil {
				log.Printf("Failed to encode message for broadcasting: %v", err)
				continue
			}

			for client := range h.clients {
				if client.room == outgoing.Room {
					select {
					case client.send <- encoded:
					default:
						log.Printf("Slow/full receiver warning: dropping message for %s", client.username)
					}
				}
			}
		}
	}
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWS(ctx *gin.Context, hub *Hub) {
	room := ctx.Query("room")
	if room == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Missing required room query"})
		return
	}

	username, err := GetUsernameFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Upgrading to WebSocket connection failed: " + err.Error()})
		return
	}

	client := &Client{
		conn:     conn,
		send:     make(chan []byte, 64),
		username: *username,
		room:     room,
	}

	conn.SetReadLimit(maxMessageSize)

	hub.register <- client
	go client.writePump()

	defer func() {
		hub.unregister <- client
		_ = conn.Close()
	}()

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("Read error for %s in room %q: %v", client.username, client.room, err)
			}
			return
		}

		if len(raw) == 0 {
			continue
		}

		// Accept either a JSON common.ChatMessage from the updated TUI or plain text
		var parsed common.ChatMessage
		text := string(raw)
		msgType := "chat"
		if err := json.Unmarshal(raw, &parsed); err == nil && parsed.Text != "" {
			text = parsed.Text
			if parsed.Type != "" {
				msgType = parsed.Type
			}
		}

		outgoing := common.ChatMessage{
			Type:      msgType,
			Room:      client.room,
			Username:  client.username,
			Text:      text,
			Timestamp: time.Now(),
		}

		hub.broadcast <- &outgoing
	}
}
