package main

import (
	"net"

	"github.com/gorilla/websocket"
	"github.com/rivo/tview"
)

// In-memory state for user session and active connections
type State struct {
	Token             string
	Username          string
	UserID            int64
	TCPConn           net.Conn
	UDPConn           *net.UDPConn
	WSConn            *websocket.Conn
	NotificationsView *tview.TextView
}
