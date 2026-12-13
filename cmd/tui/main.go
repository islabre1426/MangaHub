package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/rivo/tview"
)

var Rooms = []string{
	"General",
	"JBA",
}

func main() {
	godotenv.Load()

	state := &State{}

	defer func() {
		if state.TCPConn != nil {
			state.TCPConn.Close()
		}

		if state.UDPConn != nil {
			state.UDPConn.Close()
		}

		if state.WSConn != nil {
			DisconnectChat(state)
		}
	}()

	app := tview.NewApplication()
	hub, pages, entryButtons := NewHub(app, state)
	api := &API{
		Client: &http.Client{},
		Host:   "127.0.0.1:8080",
	}

	NewLoginPage(app, pages, api, state, entryButtons)
	NewRegisterPage(app, pages, api)
	NewDiscoverPage(app, pages, api, state)
	NewDiscussionPage(app, pages, api, state)

	for _, r := range Rooms {
		NewChatPage(r, app, pages, api, state)
	}

	err := app.
		SetRoot(hub, true).
		SetFocus(hub).
		EnableMouse(true).
		Run()

	if err != nil {
		log.Fatal(err)
	}
}
