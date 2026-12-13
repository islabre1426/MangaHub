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

func ConnectChat(room string, api *API, discussionPage *tview.Flex, app *tview.Application, pages *tview.Pages, state *State) {
	endpoint := fmt.Sprintf("ws://%s/ws?room=%s", api.Host, url.QueryEscape(room))

	header := http.Header{}
	header.Add("Token", state.Token)

	conn, _, err := websocket.DefaultDialer.Dial(endpoint, header)
	if err != nil {
		ShowPopupWidget(app, pages, fmt.Sprintf("Failed to connect to room %s: %s", room, err.Error()), discussionPage)
	}

	state.WSConn = conn
}

func DisconnectChat(state *State) {
	state.WSConn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, "bye"),
		time.Now().Add(time.Second),
	)

	state.WSConn.Close()
}

func SendChatMessage(message string, chat *tview.Grid, app *tview.Application, pages *tview.Pages, state *State) {
	if err := state.WSConn.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
		ShowPopupWidget(app, pages, "Failed to send message: "+err.Error(), chat)
	}
}

func ReadChatMessages(textView *tview.TextView, state *State) {
	for {
		_, payload, err := state.WSConn.ReadMessage()
		if err != nil {
			return
		}

		var response common.ChatMessage

		if err := json.Unmarshal(payload, &response); err != nil {
			continue
		}

		currentMessages := textView.GetText(false)

		newMessages := currentMessages + fmt.Sprintf("[green]%s[white]: %s\n", response.Username, response.Text)

		textView.SetText(newMessages)
	}
}
