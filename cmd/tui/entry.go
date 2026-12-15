package main

import (
	"fmt"
	"net/http"

	"github.com/rivo/tview"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token  string `json:"token"`
	UserID int64  `json:"user_id"`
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

			req := &loginRequest{
				Username: username,
				Password: password,
			}
			resp := &loginResponse{}

			if apiErr := api.CallAPI(http.MethodPost, "/api/auth/login", req, resp, ""); apiErr != nil {
				ShowPopupWidget(app, pages, apiErr.Error, form)
				return
			}

			state.Token = resp.Token
			state.Username = req.Username

			// Dial TCP and immediately perform the required JSON auth handshake
			tcpConn, err := StartTcpClient(state.Username, state.Token)
			if err != nil {
				ShowPopupWidget(app, pages, "TCP connect failed: "+err.Error(), form)
				return
			}

			// Dial UDP and immediately send the subscribe datagram
			udpConn, err := StartUdpClient(resp.UserID, state.Username)
			if err != nil {
				tcpConn.Close()
				ShowPopupWidget(app, pages, "UDP subscribe failed: "+err.Error(), form)
				return
			}

			state.TCPConn = tcpConn
			state.UDPConn = udpConn

			// Listen for incoming UDP new_chapter datagrams and show an in-app alert safely
			go listenUDPNotifications(app, pages, state)

			ShowPopupWidget(app, pages, "Login successfully as "+req.Username, form)

			entryButtons.Clear()
			entryButtons.
				AddItem(tview.NewTextView().SetText("Logged in as "+req.Username), 0, 1, false).
				AddItem(tview.NewButton("Logout").SetSelectedFunc(func() {
					if state.UDPConn != nil {
						UnsubscribeUdpClient(state.UDPConn, resp.UserID, state.Username)
						state.UDPConn.Close()
						state.UDPConn = nil
					}
					if state.TCPConn != nil {
						state.TCPConn.Close()
						state.TCPConn = nil
					}
					if state.WSConn != nil {
						DisconnectChat(state)
					}
					state.Token = ""
					state.Username = ""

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

func listenUDPNotifications(app *tview.Application, pages *tview.Pages, state *State) {
	for {
		if state.UDPConn == nil {
			return
		}
		notif, err := ReadUdpNotification(state.UDPConn)
		if err != nil {
			return
		}

		app.QueueUpdateDraw(func() {
			msg := fmt.Sprintf("New chapter released! Manga: %s, Chapter: %d", notif.MangaTitle, notif.Chapter)

			if state.NotificationsView != nil {
				state.NotificationsView.Write([]byte(msg + "\n"))
			}

			ShowPopupWidget(app, pages, msg, pages)
		})
	}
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

			req := &registerRequest{
				Username:       username,
				Password:       password,
				RepeatPassword: repeatPassword,
			}

			if err := api.CallAPI(http.MethodPost, "/api/auth/register", req, nil, ""); err != nil {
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
