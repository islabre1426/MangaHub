package udp

import (
	"log"
	"net"
	"sync"
)

type SubscriberSubscription struct {
	Addr      *net.UDPAddr
	Subscribe bool
}

type SubscriberHub struct {
	mu         sync.RWMutex
	conn       *net.UDPConn
	clients    map[string]*net.UDPAddr
	register   chan *net.UDPAddr
	unregister chan *net.UDPAddr
}

func NewSubscriberHub(conn *net.UDPConn) *SubscriberHub {
	return &SubscriberHub{
		conn:       conn,
		clients:    make(map[string]*net.UDPAddr),
		register:   make(chan *net.UDPAddr, 32),
		unregister: make(chan *net.UDPAddr, 32),
	}
}

func (s *SubscriberHub) SetConn(conn *net.UDPConn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conn = conn
}

func (s *SubscriberHub) Register(addr *net.UDPAddr) {
	if addr == nil {
		return
	}
	s.register <- addr
}

func (s *SubscriberHub) Unregister(addr *net.UDPAddr) {
	if addr == nil {
		return
	}
	s.unregister <- addr
}

func (s *SubscriberHub) Run() {
	for {
		select {
		case addr := <-s.register:
			if addr == nil {
				continue
			}
			s.mu.Lock()
			s.clients[addr.String()] = addr
			count := len(s.clients)
			s.mu.Unlock()
			log.Printf("Subscribed client %s to SubscriberHub (total=%d)", addr.String(), count)

		case addr := <-s.unregister:
			if addr == nil {
				continue
			}
			s.mu.Lock()
			delete(s.clients, addr.String())
			count := len(s.clients)
			s.mu.Unlock()
			log.Printf("Unsubscribed client %s from SubscriberHub (total=%d)", addr.String(), count)
		}
	}
}

func (s *SubscriberHub) Broadcast(message []byte) {
	s.mu.RLock()
	conn := s.conn
	targets := make([]*net.UDPAddr, 0, len(s.clients))
	for _, addr := range s.clients {
		targets = append(targets, addr)
	}
	s.mu.RUnlock()

	if conn == nil {
		log.Printf("SubscriberHub UDP listener connection is nil; skipping broadcast")
		return
	}

	for _, addr := range targets {
		if _, err := conn.WriteToUDP(message, addr); err != nil {
			log.Printf("Failed to write UDP message to %s: %v", addr.String(), err)
		}
	}
}
