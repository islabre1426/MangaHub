package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"mangahub/cmd/common"
	"net"
	"os"
	"strings"
)

type tcpAuthMessage struct {
	Type     string `json:"type"`
	Username string `json:"username"`
	Token    string `json:"token,omitempty"`
}

func ReadProgressUpdate(conn net.Conn) (*common.TCPProgressMessage, error) {
	if conn == nil {
		return nil, fmt.Errorf("TCP connection is nil")
	}

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("Failed to read progress update from backend: %v", err)
	}

	var message common.TCPProgressMessage
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &message); err != nil {
		return nil, fmt.Errorf("Failed to decode progress update from backend: %v", err)
	}

	return &message, nil
}

func StartTcpClient(username string, token string) (net.Conn, error) {
	tcpPort, ok := os.LookupEnv("TCP_PORT")
	if !ok || tcpPort == "" {
		tcpPort = "9090"
	}

	addr := "127.0.0.1:" + tcpPort
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("Failed to start TCP client: %v", err)
	}

	authPayload, err := json.Marshal(tcpAuthMessage{
		Type:     "auth",
		Username: username,
		Token:    token,
	})

	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("Failed to encode TCP auth message: %v", err)
	}

	if _, err := fmt.Fprintln(conn, string(authPayload)); err != nil {
		conn.Close()
		return nil, fmt.Errorf("Failed to send TCP auth handshake: %v", err)
	}

	return conn, nil
}
