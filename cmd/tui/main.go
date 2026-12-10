package main

import (
	"log"

	"github.com/rivo/tview"
)

func main() {
	state := &State{}

	defer state.TCPConn.Close()

	app := tview.NewApplication()
	pages := tview.NewPages()
	api := &API{
		Host: "http://127.0.0.1:8000",
	}

	loginPage := NewLoginPage(app, pages, api, state)
	registerPage := NewRegisterPage(app, pages, api)

	pages.AddPage("page-login", loginPage, true, true)
	pages.AddPage("page-register", registerPage, true, false)

	err := app.
		SetRoot(pages, true).
		SetFocus(pages).
		EnableMouse(true).
		Run()

	if err != nil {
		log.Fatal(err)
	}
}
