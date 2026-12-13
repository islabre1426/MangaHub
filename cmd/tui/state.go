package main

import (
	"net"

	"github.com/gorilla/websocket"
)

// In-memory state for user information
type State struct {
	Token    string
	Username string
	TCPConn  net.Conn
	UDPConn  *net.UDPConn
	WSConn   *websocket.Conn
}
