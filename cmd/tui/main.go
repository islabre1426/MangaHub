package main

import (
	"log"

	"github.com/rivo/tview"
)

func main() {
	app := tview.NewApplication()
	pages := tview.NewPages()

	pages.AddPage(
		"page-landing",
		NewCenterWidget(0, 0, NewLandingWidget(pages)),
		true, true,
	)

	pages.AddPage(
		"page-login",
		NewCenterWidget(0, 0, NewLoginWidget(app, pages)),
		true, false,
	)

	pages.AddPage(
		"page-register",
		NewCenterWidget(0, 0, NewRegisterWidget(app, pages)),
		true, false,
	)

	err := app.
		SetRoot(pages, true).
		SetFocus(pages).
		EnableMouse(true).
		Run()

	if err != nil {
		log.Fatal(err)
	}
}
