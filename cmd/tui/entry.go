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

func NewLoginPage(app *tview.Application, pages *tview.Pages, api *API, state *State, entryButtons *tview.Flex) {
	loginForm := newLoginForm(app, pages, api, state, entryButtons)
	pages.AddPage("page-login", loginForm, true, false)
}

func NewRegisterPage(app *tview.Application, pages *tview.Pages, api *API) {
	registerForm := newRegisterForm(app, pages, api)
	pages.AddPage("page-register", registerForm, true, false)
}

func newLoginForm(app *tview.Application, pages *tview.Pages, api *API, state *State, entryButtons *tview.Flex) *tview.Form {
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

			entryButtons.Clear()
			entryButtons.
				AddItem(tview.NewTextView().SetText("Logged in as "+loginRequest.Username), 0, 1, false).
				AddItem(tview.NewButton("Logout").SetSelectedFunc(func() {
					state.Token = ""
					state.Username = ""
					state.TCPConn.Close()
					state.UDPConn.Close()

					ShowPopupWidget(app, pages, "Logged out successfully!", pages)

					pages.SwitchToPage("page-discover")

					entryButtons.Clear()
					entryButtons.
						AddItem(newHubButton("Login", app, pages, state), 0, 1, false).
						AddItem(newHubButton("Register", app, pages, state), 0, 1, false)
				}), 0, 1, false)

			NewLibraryPage(app, pages, api, state)

			pages.SwitchToPage("page-discover")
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

			err := api.CallAPI(http.MethodPost, "/api/auth/register", registerRequest, nil, "")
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
