package main

import "net"

// In-memory state for user information
type State struct {
	Token    string
	Username string
	TCPConn  net.Conn
	UDPConn  *net.UDPConn
}
