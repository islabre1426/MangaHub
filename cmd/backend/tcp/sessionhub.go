package tcp

import (
	"fmt"
	"log"
	"net"
	"sync"
)

type SessionClient struct {
	username string
	conn     net.Conn
}

type SessionHub struct {
	mu         sync.RWMutex
	clients    map[string]map[net.Conn]bool
	register   chan SessionClient
	unregister chan SessionClient
}

func NewSessionHub() *SessionHub {
	return &SessionHub{
		clients:    make(map[string]map[net.Conn]bool),
		register:   make(chan SessionClient, 32),
		unregister: make(chan SessionClient, 32),
	}
}

func (s *SessionHub) Run() {
	for {
		select {
		case client := <-s.register:
			if client.username == "" || client.conn == nil {
				continue
			}
			s.mu.Lock()
			if s.clients[client.username] == nil {
				s.clients[client.username] = make(map[net.Conn]bool)
			}
			s.clients[client.username][client.conn] = true
			count := len(s.clients[client.username])
			s.mu.Unlock()
			log.Printf("Registered a session for %s in SessionHub (sessions=%d)", client.username, count)

		case client := <-s.unregister:
			if client.username == "" || client.conn == nil {
				continue
			}
			s.mu.Lock()
			if userConns, ok := s.clients[client.username]; ok {
				delete(userConns, client.conn)
				if len(userConns) == 0 {
					delete(s.clients, client.username)
				}
			}
			s.mu.Unlock()
			log.Printf("Unregistered a session of %s from SessionHub", client.username)
		}
	}
}

// BroadcastToOthers pushes a progress update only to other active sessions of the same user.
func (s *SessionHub) BroadcastToOthers(username string, excludeConn net.Conn, message string) {
	s.mu.RLock()
	userConns := s.clients[username]
	targets := make([]net.Conn, 0, len(userConns))
	for conn := range userConns {
		if conn != excludeConn {
			targets = append(targets, conn)
		}
	}
	s.mu.RUnlock()

	for _, conn := range targets {
		if _, err := fmt.Fprintln(conn, message); err != nil {
			log.Printf("Failed to write TCP message to %s: %v", username, err)
		}
	}
}

func (s *SessionHub) Broadcast(username string, message string) {
	s.BroadcastToOthers(username, nil, message)
}
