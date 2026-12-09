package tcp

import (
	"fmt"
	"log"
	"net"
)

type SessionClient struct {
	username string
	conn     net.Conn
}

type SessionHub struct {
	clients    map[string]map[net.Conn]bool
	register   chan SessionClient
	unregister chan SessionClient
}

func NewSessionHub() *SessionHub {
	return &SessionHub{
		clients:    make(map[string]map[net.Conn]bool),
		register:   make(chan SessionClient),
		unregister: make(chan SessionClient),
	}
}

func (s *SessionHub) Run() {
	for {
		select {
		case client := <-s.register:
			s.clients[client.username][client.conn] = true
			log.Printf("Registered a session from %s to SessionHub", client.username)

		case client := <-s.unregister:
			if _, ok := s.clients[client.username][client.conn]; ok {
				delete(s.clients[client.username], client.conn)
				log.Printf("Unregistered a session of %s from SessionHub", client.username)
			}
		}
	}
}

func (s *SessionHub) Broadcast(username string, message string) {
	for conn, _ := range s.clients[username] {
		if _, err := fmt.Fprintln(conn, message); err != nil {
			log.Printf("Failed to write TCP messages to %s: %v", username, err)
		}
	}
}
