package main

import (
	"net/http"

	"github.com/rivo/tview"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

type registerRequest struct {
	Username       string `json:"username"`
	Password       string `json:"password"`
	RepeatPassword string `json:"repeatPassword"`
}

func NewLoginPage(app *tview.Application, pages *tview.Pages, api *API, state *State) tview.Primitive {
	container := NewContainer()
	loginForm := newLoginForm(app, pages, api, state)

	container.AddItem(loginForm, 1, 1, 1, 1, 0, 0, true)

	return container
}

func NewRegisterPage(app *tview.Application, pages *tview.Pages, api *API) tview.Primitive {
	container := NewContainer()
	loginForm := newRegisterForm(app, pages, api)

	container.AddItem(loginForm, 1, 1, 1, 1, 0, 0, true)

	return container
}

func newLoginForm(app *tview.Application, pages *tview.Pages, api *API, state *State) *tview.Form {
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
				ShowPopupWidget(app, pages, "All fields must not be empty", form)
				return
			}

			loginRequest := &loginRequest{
				Username: username,
				Password: password,
			}

			loginResponse := &loginResponse{}

			apiErr := api.CallAPI(http.MethodPost, "/api/auth/login", loginRequest, loginResponse, "")
			if apiErr != nil {
				ShowPopupWidget(app, pages, apiErr.Error, form)
				return
			}

			state.Token = loginResponse.Token
			state.Username = loginRequest.Username

			tcpConn, err := StartTcpClient()
			if err != nil {
				ShowPopupWidget(app, pages, err.Error(), form)
				return
			}

			udpConn, err := StartUdpClient()
			if err != nil {
				ShowPopupWidget(app, pages, err.Error(), form)
				return
			}

			state.TCPConn = tcpConn
			state.UDPConn = udpConn

			ShowPopupWidget(app, pages, "Login successfully as "+loginRequest.Username, form)
		}).
		AddButton("New user?", func() {
			pages.SwitchToPage("page-register")
		})

	form.SetButtonsAlign(tview.AlignCenter)

	return form
}

func newRegisterForm(app *tview.Application, pages *tview.Pages, api *API) *tview.Form {
	var username, password, repeatPassword string

	form := NewFormWidget("MangaHub Register")

	form.
		AddInputField("Username", "", 0, nil, func(text string) {
			username = text
		}).
		AddPasswordField("Password", "", 0, '*', func(text string) {
			password = text
		}).
		AddPasswordField("Repeat Password", "", 0, '*', func(text string) {
			repeatPassword = text
		}).
		AddButton("Register", func() {
			if username == "" || password == "" || repeatPassword == "" {
				ShowPopupWidget(app, pages, "All fields must not be empty", form)
				return
			}

			if password != repeatPassword {
				ShowPopupWidget(app, pages, "Password did not match", form)
				return
			}

			registerRequest := &registerRequest{
				Username:       username,
				Password:       password,
				RepeatPassword: repeatPassword,
			}

			err := api.CallAPI(http.MethodPost, "/api/auth/login", registerRequest, nil, "")
			if err != nil {
				ShowPopupWidget(app, pages, err.Error, form)
				return
			}

			ShowPopupWidget(app, pages, "Registration successful. Please login.", form)
			pages.SwitchToPage("page-login")
		}).
		AddButton("Existing user?", func() {
			pages.SwitchToPage("page-login")
		})

	form.SetButtonsAlign(tview.AlignCenter)

	return form
}
