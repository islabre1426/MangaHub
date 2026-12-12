package main

import (
	"github.com/rivo/tview"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func NewFormWidget(title string) *tview.Form {
	form := tview.NewForm()

	form.
		SetTitle(title).
		SetTitleAlign(tview.AlignCenter).
		SetBorder(true)

	return form
}

func newHubButton(name string, pages *tview.Pages) *tview.Button {
	button := tview.NewButton(name)

	button.SetSelectedFunc(func() {
		pages.SwitchToPage("page-" + cases.Lower(language.English).String(name))
	})

	return button
}

func newEntryButton(pages *tview.Pages) *tview.Flex {
	flex := tview.NewFlex()

	flex.
		AddItem(newHubButton("Login", pages), 0, 1, false).
		AddItem(newHubButton("Register", pages), 0, 1, false)

	return flex
}

func NewHub() (*tview.Grid, *tview.Pages, *tview.Flex) {
	grid := tview.NewGrid()
	header := tview.NewGrid()
	navButtons := tview.NewFlex()
	pages := tview.NewPages()
	footer := tview.NewTextView()

	header.
		SetRows(0, 0, 0).
		SetColumns(0, 0)

	entryButtons := newEntryButton(pages)

	navButtons.
		AddItem(newHubButton("Discover", pages), 0, 1, false).
		AddItem(newHubButton("Discussion", pages), 0, 1, false).
		AddItem(newHubButton("Library", pages), 0, 1, false)

	header.
		AddItem(tview.NewTextView().SetText("MangaHub"), 1, 0, 1, 1, 0, 0, false).
		AddItem(entryButtons, 0, 1, 1, 1, 0, 0, false).
		AddItem(navButtons, 2, 1, 1, 1, 0, 0, false)

	footer.
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true).
		SetText("[green]Left Click[white]: Select | [green]Ctrl+C[white]: Exit the app")

	grid.
		SetRows(3, 0, 1).
		SetColumns(0, 0, 0).
		SetBorders(true)

	grid.
		AddItem(header, 0, 0, 1, 3, 3, 0, false).
		AddItem(pages, 1, 0, 1, 3, 0, 0, true).
		AddItem(footer, 2, 0, 1, 3, 0, 0, false)

	return grid, pages, entryButtons
}

func ShowPopupWidget(app *tview.Application, pages *tview.Pages, message string, focusBack tview.Primitive) {
	modalPage := "page-error-modal"

	modal := tview.NewModal()

	modal.SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(_ int, _ string) {
			pages.RemovePage(modalPage)

			if focusBack != nil {
				app.SetFocus(focusBack)
			}
		})

	pages.AddPage(modalPage, modal, false, true)
	app.SetFocus(modal)
}
