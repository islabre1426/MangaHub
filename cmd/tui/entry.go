package main

import "github.com/rivo/tview"

func NewLandingWidget(pages *tview.Pages) tview.Primitive {
	form := NewFormWidget("MangaHub Landing Page")

	form.
		AddButton("Login", func() {
			pages.SwitchToPage("page-login")
		}).
		AddButton("Register", func() {
			pages.SwitchToPage("page-register")
		})

	form.SetButtonsAlign(tview.AlignCenter)

	return form
}

func NewLoginWidget(app *tview.Application, pages *tview.Pages) tview.Primitive {
	var username, password string

	form := NewFormWidget("MangaHub Login")

	form.
		AddInputField("Username", "", 0, nil, func(text string) {
			username = text
		}).
		AddPasswordField("Password", "", 0, '*', func(text string) {
			password = text
		}).
		AddButton("Login", func() {
			if username == "" || password == "" {
				ShowErrorWidget(app, pages, "All fields must not be empty", form)
				return
			}
		}).
		AddButton("Go Back", func() {
			pages.SwitchToPage("page-landing")
		})

	return form
}

func NewRegisterWidget(app *tview.Application, pages *tview.Pages) tview.Primitive {
	var username, password, rememberPassword string

	form := NewFormWidget("MangaHub Register")

	form.
		AddInputField("Username", "", 0, nil, func(text string) {
			username = text
		}).
		AddPasswordField("Password", "", 0, '*', func(text string) {
			password = text
		}).
		AddPasswordField("Repeat Password", "", 0, '*', func(text string) {
			rememberPassword = text
		}).
		AddButton("Register", func() {
			if username == "" || password == "" || rememberPassword == "" {
				ShowErrorWidget(app, pages, "All fields must not be empty", form)
				return
			}

			if password != rememberPassword {
				ShowErrorWidget(app, pages, "Password did not match", form)
				return
			}
		}).
		AddButton("Go Back", func() {
			pages.SwitchToPage("page-landing")
		})

	return form
}
