package main

import (
	"log"

	"github.com/rivo/tview"
)

func main() {
	state := &State{}

	defer func() {
		if state.TCPConn != nil {
			state.TCPConn.Close()
		}

		if state.UDPConn != nil {
			state.UDPConn.Close()
		}
	}()

	app := tview.NewApplication()
	hub, pages, entryButtons := NewHub()
	api := &API{
		Host: "http://127.0.0.1:8080",
	}

	NewLoginPage(app, pages, api, state, entryButtons)
	NewRegisterPage(app, pages, api)
	NewDiscoverPage(app, pages, api, state)

	err := app.
		SetRoot(hub, true).
		SetFocus(hub).
		EnableMouse(true).
		Run()

	if err != nil {
		log.Fatal(err)
	}
}
