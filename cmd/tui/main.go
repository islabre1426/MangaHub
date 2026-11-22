package main

import (
	"log"

	"github.com/rivo/tview"
)

var (
	Pages = tview.NewPages()
)

func main() {
	app := tview.NewApplication()

	Pages.AddPage(
		"page-landing",
		NewCenterWidget(0, 0, NewLandingWidget()),
		true, true,
	)

	Pages.AddPage(
		"page-login",
		NewCenterWidget(0, 0, NewLoginWidget()),
		true, false,
	)

	Pages.AddPage(
		"page-register",
		NewCenterWidget(0, 0, NewRegisterWidget()),
		true, false,
	)

	if err := app.SetRoot(Pages, true).SetFocus(Pages).Run(); err != nil {
		log.Fatal(err)
	}
}
