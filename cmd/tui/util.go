package main

import "github.com/rivo/tview"

func NewFormWidget(title string) *tview.Form {
	form := tview.NewForm()

	form.
		SetTitle(title).
		SetTitleAlign(tview.AlignCenter).
		SetBorder(true)

	return form
}

func NewContainer() *tview.Grid {
	grid := tview.NewGrid()
	footer := tview.NewTextView()

	footer.
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true).
		SetText(`
[green]Left Click[white]: Select | [green]Ctrl+C[white]: Exit the app
		`)

	grid.
		SetRows(3, 0, 3).
		SetColumns(0, 0, 0)

	grid.AddItem(footer, 2, 0, 1, 3, 3, 0, false)

	return grid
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
