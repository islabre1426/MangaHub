package tcp

import (
	"bufio"
	"encoding/json"
	"log"
	"net"
	"os"
	"strings"

	"mangahub/cmd/common"
)

func handleTcpClient(conn net.Conn, sessionHub *SessionHub) {
	session := SessionClient{
		conn: conn,
	}

	defer func() {
		_ = conn.Close()
		if session.username != "" {
			sessionHub.unregister <- session
		}
	}()

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 4096), 64*1024)

	for scanner.Scan() {
		payload := strings.TrimSpace(scanner.Text())
		if payload == "" {
			continue
		}

		// First client message authenticates/registers the session
		if session.username == "" {
			var authMessage common.TCPAuthMessage
			if err := json.Unmarshal([]byte(payload), &authMessage); err != nil || authMessage.Username == "" {
				log.Printf("Invalid TCP auth handshake from %s: %v", conn.RemoteAddr(), err)
				return
			}

			session.username = authMessage.Username
			sessionHub.register <- session
			continue
		}

		var message common.TCPProgressMessage
		if err := json.Unmarshal([]byte(payload), &message); err != nil {
			log.Printf("Failed to decode TCP progress message from %s: %v", session.username, err)
			continue
		}

		if message.Type == "" {
			message.Type = "progress_updated"
		}

		encoded, err := json.Marshal(&message)
		if err != nil {
			log.Printf("Failed to encode TCP progress message: %v", err)
			continue
		}

		sessionHub.BroadcastToOthers(session.username, conn, string(encoded))
	}

	if err := scanner.Err(); err != nil {
		log.Printf("TCP read error for %s: %v", session.username, err)
	}
}

func StartTcpServer(sessionHub *SessionHub) {
	if sessionHub == nil {
		sessionHub = NewSessionHub()
		go sessionHub.Run()
	}

	tcpPort, ok := os.LookupEnv("TCP_PORT")
	if !ok || tcpPort == "" {
		tcpPort = "9090"
	}

	addr := "127.0.0.1:" + tcpPort
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("Failed to start TCP server: ", err)
	}
	defer listener.Close()

	log.Println("MangaHub TCP server listening on", addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Failed to accept incoming TCP connection:", err)
			continue
		}

		go handleTcpClient(conn, sessionHub)
	}
}
