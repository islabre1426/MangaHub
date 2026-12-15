package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/rivo/tview"
)

var Rooms = []string{
	"General",
	"JBA",
}

func main() {
	_ = godotenv.Load()

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	state := &State{}

	defer func() {
		DisconnectChat(state)
		if state.TCPConn != nil {
			_ = state.TCPConn.Close()
		}
		if state.UDPConn != nil {
			_ = state.UDPConn.Close()
		}
	}()

	app := tview.NewApplication()
	hub, pages, entryButtons := NewHub(app, state)
	api := &API{
		Client: &http.Client{},
		Host:   "127.0.0.1:" + httpPort,
	}

	NewLoginPage(app, pages, api, state, entryButtons)
	NewRegisterPage(app, pages, api)
	NewDiscoverPage(app, pages, api, state)
	NewDiscussionPage(app, pages, api, state)
	NewNotificationsPage(pages, state)

	pages.SwitchToPage("page-discover")

	if err := app.
		SetRoot(hub, true).
		SetFocus(hub).
		EnableMouse(true).
		Run(); err != nil {
		log.Fatal(err)
	}
}
