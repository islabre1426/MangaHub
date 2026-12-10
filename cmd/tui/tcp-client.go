package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"mangahub/cmd/common"
	"net"
	"os"
)

func SendProgressUpdate(conn net.Conn, message common.TCPProgressMessage) error {
	payload, err := json.Marshal(&message)
	if err != nil {
		return fmt.Errorf("Failed to encode message for TCP request: %v", err)
	}

	if _, err := fmt.Fprintln(conn, string(payload)); err != nil {
		return fmt.Errorf("Failed to send progress update to backend: %v", err)
	}

	return nil
}

func ReadProgressUpdate(conn net.Conn) (*common.TCPProgressMessage, error) {
	var message common.TCPProgressMessage

	reader := bufio.NewReader(conn)

	response, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("Failed to read progress update from backend: %v", err)
	}

	if err := json.Unmarshal([]byte(response), &message); err != nil {
		return nil, fmt.Errorf("Failed to decode progress update from backend: %v", err)
	}

	return &message, nil
}

func StartTcpClient() (net.Conn, error) {
	tcpPort, ok := os.LookupEnv("TCP_PORT")
	if !ok || tcpPort == "" {
		return nil, fmt.Errorf("TCP_PORT is missing or has empty value in .env")
	}

	addr := "127.0.0.1:" + tcpPort

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("Failed to start TCP client: %v", err)
	}

	return conn, nil
}
