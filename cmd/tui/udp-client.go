package main

import (
	"encoding/json"
	"fmt"
	"mangahub/cmd/common"
	"net"
	"os"
)

var bufferSize = 1024

func ReadNewChapterUpdate(conn *net.UDPConn) (*common.UDPMessage, error) {
	var payload common.UDPMessage

	buffer := make([]byte, bufferSize)
	n, err := conn.Read(buffer)

	if err != nil {
		return nil, fmt.Errorf("Failed to read new chapter update: %v", err)
	}

	message := buffer[:n]

	if err := json.Unmarshal(message, &payload); err != nil {
		return nil, fmt.Errorf("Failed to decode new chapter update: %v", err)
	}

	return &payload, nil
}

func StartUdpClient() (*net.UDPConn, error) {
	udpPort, ok := os.LookupEnv("UDP_PORT")
	if !ok || udpPort == "" {
		return nil, fmt.Errorf("UDP_PORT is missing or has empty value in .env")
	}

	addr := "127.0.0.1:" + udpPort

	resolvedAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("Failed to resolve UDP address for %s: %v", addr, err)
	}

	conn, err := net.DialUDP("udp", nil, resolvedAddr)
	if err != nil {
		return nil, fmt.Errorf("Failed to connect to start admin UDP client: %v", err)
	}

	return conn, nil
}
