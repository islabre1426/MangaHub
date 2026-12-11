package udp

import (
	"log"
	"net"
)

type SubscriberHub struct {
	clients  map[*net.UDPAddr]bool
	register chan *net.UDPAddr
}

func NewSubscriberHub() *SubscriberHub {
	return &SubscriberHub{
		clients:  make(map[*net.UDPAddr]bool),
		register: make(chan *net.UDPAddr),
	}
}

func (s *SubscriberHub) Run() {
	for {
		client := <-s.register
		s.clients[client] = true
		log.Printf("Subscribed client %s to SubscriberHub", client.String())
	}
}

func (s *SubscriberHub) Broadcast(conn *net.UDPConn, message []byte) {
	for client := range s.clients {
		if _, err := conn.WriteToUDP(message, client); err != nil {
			log.Printf("Failed to write UDP message to %s: %v", client.String(), err)
		}
	}
}
