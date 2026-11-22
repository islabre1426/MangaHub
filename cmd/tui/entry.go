package main

import "github.com/rivo/tview"

func NewLandingWidget() tview.Primitive {
	form := NewFormWidget("MangaHub Landing Page")

	form.
		AddButton("Login", func() {
			Pages.SwitchToPage("page-login")
		}).
		AddButton("Register", func() {
			Pages.SwitchToPage("page-register")
		})

	form.SetButtonsAlign(tview.AlignCenter)

	return form
}

func NewLoginWidget() tview.Primitive {
	form := NewFormWidget("MangaHub Login")

	form.
		AddInputField("Username", "", 0, nil, nil).
		AddPasswordField("Password", "", 0, '*', nil).
		AddCheckbox("Remember Me", false, nil).
		AddButton("Login", nil).
		AddButton("Go Back", func() {
			Pages.SwitchToPage("page-landing")
		})

	return form
}

func NewRegisterWidget() tview.Primitive {
	form := NewFormWidget("MangaHub Register")

	form.
		AddInputField("Username", "", 0, nil, nil).
		AddPasswordField("Password", "", 0, '*', nil).
		AddPasswordField("Repeat Password", "", 0, '*', nil).
		AddButton("Register", nil).
		AddButton("Go Back", func() {
			Pages.SwitchToPage("page-landing")
		})

	return form
}
