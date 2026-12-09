package endpoints

import (
	"encoding/json"
	"fmt"
	"log"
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

type ChatMessage struct {
	Type      string    `json:"type"`
	Room      string    `json:"room"`
	Username  string    `json:"username"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
}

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

func (c *Client) writePump(hub *Hub) {
	for payload := range c.send {
		if err := c.conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
			fmt.Printf("Write deadline error for %s: %v", c.username, err)
			return
		}

		if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
			fmt.Printf("Write failed for %s: %v", c.username, err)
			return
		}
	}
}

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan *ChatMessage
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *ChatMessage),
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

	defer conn.Close()

	client := &Client{
		conn:     conn,
		send:     make(chan []byte),
		username: *username,
		room:     room,
	}

	conn.SetReadLimit(maxMessageSize)

	hub.register <- client
	go client.writePump(hub)

	defer func() {
		hub.unregister <- client
		conn.Close()
	}()

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Read error for %s: %v", client.username, err)})
				return
			}
		}

		if len(raw) == 0 {
			continue
		}

		outgoing := ChatMessage{
			Type:      "chat",
			Room:      client.room,
			Username:  client.username,
			Text:      string(raw),
			Timestamp: time.Now(),
		}

		hub.broadcast <- &outgoing
	}
}
