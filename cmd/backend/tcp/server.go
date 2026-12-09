package tcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
)

type TCPProgressMessage struct {
	Type    string `json:"type"`
	MangaID int64  `json:"manga_id"`
	Chapter int    `json:"chapter,omitempty"`
	Status  string `json:"status,omitempty"`
	Version int    `json:"version"`
}

type TCPAuthMessage struct {
	Username string `json:"username"`
}

func handleTcpClient(conn net.Conn, sessionHub *SessionHub) {
	session := SessionClient{
		username: "",
		conn:     conn,
	}

	defer func() {
		conn.Close()
		sessionHub.unregister <- session
	}()

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		payload := scanner.Text()

		if err := scanner.Err(); err != nil {
			fmt.Println("Failed to read TCP message from client:", err)
			continue
		}

		// First-time usage -> Register session to user
		if session.username == "" {
			var authMessage TCPAuthMessage

			if err := json.Unmarshal([]byte(payload), &authMessage); err != nil {
				fmt.Println("Failed to decode JSON message from TCP:", err)
				continue
			}

			session.username = authMessage.Username

			sessionHub.register <- session
		} else {
			var message TCPProgressMessage

			if err := json.Unmarshal([]byte(payload), &message); err != nil {
				fmt.Println("Failed to decode JSON message from TCP:", err)
				continue
			}

			sessionHub.Broadcast(session.username, payload)
		}
	}
}

func StartTcpServer() {
	sessionHub := NewSessionHub()
	go sessionHub.Run()

	tcpPort, ok := os.LookupEnv("TCP_PORT")
	if !ok || tcpPort == "" {
		log.Fatal("TCP_PORT is missing or has empty value in .env")
	}

	addr := "127.0.0.1:" + tcpPort

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("Failed to start TCP server: ", err)
	}

	defer listener.Close()

	fmt.Println("MangaHub TCP server listening on", addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Failed to accept incoming connection:", err)
			continue
		}

		go handleTcpClient(conn, sessionHub)
	}
}
