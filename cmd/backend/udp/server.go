package udp

import (
	"encoding/json"
	"log"
	"mangahub/cmd/common"
	"net"
	"os"
	"strings"
)

const udpServerBufferSize = 4096

func StartUdpServer(conn *net.UDPConn, subscriberHub *SubscriberHub) {
	if subscriberHub == nil {
		log.Fatal("SubscriberHub must not be nil")
	}

	if conn == nil {
		udpPort, ok := os.LookupEnv("UDP_PORT")
		if !ok || udpPort == "" {
			udpPort = "9091"
		}

		addr := "127.0.0.1:" + udpPort
		resolvedAddr, err := net.ResolveUDPAddr("udp", addr)
		if err != nil {
			log.Fatalf("Failed to resolve UDP address for %s: %v", addr, err)
		}

		conn, err = net.ListenUDP("udp", resolvedAddr)
		if err != nil {
			log.Fatal("Failed to start UDP server: ", err)
		}
		defer conn.Close()
		log.Println("MangaHub UDP server listening on", addr)
	} else {
		subscriberHub.SetConn(conn)
		log.Println("MangaHub UDP server listening on", conn.LocalAddr())
	}

	buffer := make([]byte, udpServerBufferSize)

	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Println("Failed to read UDP incoming message:", err)
			continue
		}

		raw := strings.TrimSpace(string(buffer[:n]))
		if raw == "" {
			continue
		}

		var msg struct {
			Type     string `json:"type"`
			UserID   int64  `json:"user_id"`
			Username string `json:"username"`
		}

		if err := json.Unmarshal([]byte(raw), &msg); err != nil {
			// Fallback: treat bare datagram as a subscribe request if JSON isn't sent
			subscriberHub.Register(clientAddr)
			continue
		}

		switch msg.Type {
		case "subscribe", "":
			subscriberHub.Register(clientAddr)
		case "unsubscribe":
			subscriberHub.Unregister(clientAddr)
		default:
			log.Printf("Ignoring unknown UDP control type %q from %s", msg.Type, clientAddr.String())
		}

		_ = common.UDPMessage{}
	}
}
