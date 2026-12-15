package main

import (
	"encoding/json"
	"fmt"
	"mangahub/cmd/common"
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rivo/tview"
)

func ConnectChat(room string, api *API, messagesView *tview.TextView, app *tview.Application, pages *tview.Pages, state *State) {
	endpoint := fmt.Sprintf("ws://%s/ws?room=%s", api.Host, url.QueryEscape(room))

	header := http.Header{}
	header.Set("Authorization", "Bearer "+state.Token)
	header.Set("Token", state.Token)

	conn, _, err := websocket.DefaultDialer.Dial(endpoint, header)
	if err != nil {
		app.QueueUpdateDraw(func() {
			ShowPopupWidget(app, pages, fmt.Sprintf("Failed to connect to room %s: %s", room, err.Error()), messagesView)
		})
		return
	}

	state.WSConn = conn
	go ReadChatMessages(conn, messagesView, app)
}

func DisconnectChat(state *State) {
	if state.WSConn == nil {
		return
	}

	conn := state.WSConn
	state.WSConn = nil

	_ = conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, "bye"),
		time.Now().Add(time.Second),
	)
	_ = conn.Close()
}

func SendChatMessage(room string, text string, chat *tview.Grid, app *tview.Application, pages *tview.Pages, state *State) {
	if state.WSConn == nil {
		ShowPopupWidget(app, pages, "Not connected to chat room", chat)
		return
	}

	outbound := common.ChatMessage{
		Type:     "chat",
		Room:     room,
		Username: state.Username,
		Text:     text,
	}

	payload, err := json.Marshal(outbound)
	if err != nil {
		ShowPopupWidget(app, pages, "Failed to encode message: "+err.Error(), chat)
		return
	}

	if err := state.WSConn.WriteMessage(websocket.TextMessage, payload); err != nil {
		ShowPopupWidget(app, pages, "Failed to send message: "+err.Error(), chat)
	}
}

func ReadChatMessages(conn *websocket.Conn, textView *tview.TextView, app *tview.Application) {
	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}

		var incoming common.ChatMessage
		if err := json.Unmarshal(payload, &incoming); err != nil {
			continue
		}

		sender := incoming.Username
		if sender == "" {
			sender = "User"
		}

		app.QueueUpdateDraw(func() {
			fmt.Fprintf(textView, "[green]%s[white]: %s\n", sender, incoming.Text)
		})
	}
}
