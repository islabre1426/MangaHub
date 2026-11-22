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

func NewCenterWidget(width, height int, p tview.Primitive) tview.Primitive {
	outerFlex := tview.NewFlex()
	innerFlex := tview.NewFlex()

	innerFlex.
		SetDirection(tview.FlexColumnCSS).
		AddItem(nil, 0, 1, false).
		AddItem(p, height, 1, true).
		AddItem(nil, 0, 1, false)

	outerFlex.
		AddItem(nil, 0, 1, false).
		AddItem(innerFlex, width, 1, true).
		AddItem(nil, 0, 1, false)

	return outerFlex
}

func ShowErrorWidget(app *tview.Application, pages *tview.Pages, message string, focusBack tview.Primitive) {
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
