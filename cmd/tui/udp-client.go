package main

import (
	"encoding/json"
	"fmt"
	"mangahub/cmd/common"
	"net"
	"os"
)

const udpBufferSize = 4096

type udpSubscriptionMessage struct {
	Type     string `json:"type"`
	UserID   int64  `json:"user_id,omitempty"`
	Username string `json:"username,omitempty"`
}

func ReadUdpNotification(conn *net.UDPConn) (*common.UDPMessage, error) {
	if conn == nil {
		return nil, fmt.Errorf("UDP connection is nil")
	}

	buffer := make([]byte, udpBufferSize)
	n, err := conn.Read(buffer)
	if err != nil {
		return nil, fmt.Errorf("Failed to read new chapter update: %v", err)
	}

	var payload common.UDPMessage
	if err := json.Unmarshal(buffer[:n], &payload); err != nil {
		return nil, fmt.Errorf("Failed to decode new chapter update: %v", err)
	}

	return &payload, nil
}

func StartUdpClient(userID int64, username string) (*net.UDPConn, error) {
	udpPort, ok := os.LookupEnv("UDP_PORT")
	if !ok || udpPort == "" {
		udpPort = "9091"
	}

	addr := "127.0.0.1:" + udpPort
	resolvedAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("Failed to resolve UDP address for %s: %v", addr, err)
	}

	conn, err := net.DialUDP("udp", nil, resolvedAddr)
	if err != nil {
		return nil, fmt.Errorf("Failed to connect UDP client: %v", err)
	}

	subPayload, err := json.Marshal(&udpSubscriptionMessage{
		Type:     "subscribe",
		UserID:   userID,
		Username: username,
	})
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("Failed to encode UDP subscribe datagram: %v", err)
	}

	if _, err := conn.Write(subPayload); err != nil {
		conn.Close()
		return nil, fmt.Errorf("Failed to send UDP subscribe datagram: %v", err)
	}

	return conn, nil
}

func UnsubscribeUdpClient(conn *net.UDPConn, userID int64, username string) {
	if conn == nil {
		return
	}
	unsubPayload, err := json.Marshal(udpSubscriptionMessage{
		Type:     "unsubscribe",
		UserID:   userID,
		Username: username,
	})
	if err == nil {
		_, _ = conn.Write(unsubPayload)
	}
}
