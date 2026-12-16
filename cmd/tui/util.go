package main

import (
	"strings"

	"github.com/rivo/tview"
)

func NewFormWidget(title string) *tview.Form {
	form := tview.NewForm()
	form.
		SetTitle(title).
		SetTitleAlign(tview.AlignCenter).
		SetBorder(true)
	return form
}

func newHubButton(name string, app *tview.Application, pages *tview.Pages, state *State) *tview.Button {
	button := tview.NewButton(name)

	button.SetSelectedFunc(func() {
		if name == "Library" && state.Token == "" {
			ShowPopupWidget(app, pages, "Error: Login is required to view library", nil)
			return
		}
		pages.SwitchToPage("page-" + strings.ToLower(name))
	})

	return button
}

func newEntryButton(app *tview.Application, pages *tview.Pages, state *State) *tview.Flex {
	flex := tview.NewFlex()
	flex.
		AddItem(newHubButton("Login", app, pages, state), 0, 1, false).
		AddItem(newHubButton("Register", app, pages, state), 0, 1, false)
	return flex
}

func NewNotificationsPage(pages *tview.Pages, state *State) {
	notifView := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true)
	notifView.SetBorder(true).SetTitle("Chapter Notifications")
	state.NotificationsView = notifView
	pages.AddPage("page-notifications", notifView, true, false)
}

func NewHub(app *tview.Application, state *State) (*tview.Grid, *tview.Pages, *tview.Flex) {
	grid := tview.NewGrid()
	header := tview.NewGrid()
	navButtons := tview.NewFlex()
	pages := tview.NewPages()
	footer := tview.NewTextView()

	header.SetRows(1, 1, 1).SetColumns(0, 0)

	entryButtons := newEntryButton(app, pages, state)

	navButtons.
		AddItem(newHubButton("Discover", app, pages, state), 0, 1, false).
		AddItem(newHubButton("Discussion", app, pages, state), 0, 1, false).
		AddItem(newHubButton("Library", app, pages, state), 0, 1, false).
		AddItem(newHubButton("Notifications", app, pages, state), 0, 1, false)

	header.
		AddItem(tview.NewTextView().SetText("MangaHub"), 1, 0, 1, 1, 0, 0, false).
		AddItem(entryButtons, 0, 1, 1, 1, 0, 0, false).
		AddItem(navButtons, 2, 1, 1, 1, 0, 0, false)

	footer.
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true).
		SetText("[green]Enter/Click[white]: Select | [green]Ctrl+C[white]: Exit the app")

	grid.SetRows(3, 0, 1).SetColumns(0, 0, 0).SetBorders(true)
	grid.
		AddItem(header, 0, 0, 1, 3, 0, 0, false).
		AddItem(pages, 1, 0, 1, 3, 0, 0, true).
		AddItem(footer, 2, 0, 1, 3, 0, 0, false)

	return grid, pages, entryButtons
}

func ShowPopupWidget(app *tview.Application, pages *tview.Pages, message string, focusBack tview.Primitive, onConfirm ...func()) {
	modalPage := "page-error-modal"

	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(_ int, _ string) {
			pages.RemovePage(modalPage)
			if focusBack != nil {
				app.SetFocus(focusBack)
			}

			for _, fn := range onConfirm {
				if fn != nil {
					fn()
				}
			}
		})

	pages.AddPage(modalPage, modal, false, true)
	app.SetFocus(modal)
}
