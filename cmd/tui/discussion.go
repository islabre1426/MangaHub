package main

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func NewDiscussionPage(app *tview.Application, pages *tview.Pages, api *API, state *State) {
	flex := tview.NewFlex()

	flex.SetDirection(tview.FlexColumnCSS)

	list := tview.NewList()

	list.AddItem("Available room", "", '1', nil)

	for i, r := range Rooms {
		list.AddItem(r, "", rune(i), func() {
			if state.Token == "" {
				ShowPopupWidget(app, pages, "Error: Login is required to enter discussion", nil)
				return
			}

			if state.WSConn != nil {
				DisconnectChat(state)
			}

			ConnectChat(r, api, flex, app, pages, state)

			pages.SwitchToPage("page-discussion-" + r)
		})
	}

	flex.AddItem(list, 0, 1, true)

	pages.AddPage("page-discussion", flex, true, false)
}

func NewChatPage(room string, app *tview.Application, pages *tview.Pages, api *API, state *State) {
	grid := tview.NewGrid()

	chat := tview.NewGrid()
	leaveButton := tview.NewButton("Leave chat")
	messages := tview.NewTextView()
	messageBox := tview.NewInputField()

	chat.
		SetRows(1, 0, 1).
		SetColumns(0)

	chat.
		AddItem(leaveButton, 0, 0, 1, 1, 0, 0, false).
		AddItem(messages, 1, 0, 1, 1, 0, 0, false).
		AddItem(messageBox, 2, 0, 1, 1, 0, 0, true)

	messages.SetScrollable(true)

	messageBox.SetDoneFunc(func(_ tcell.Key) {
		SendChatMessage(messageBox.GetText(), chat, app, pages, state)
	})

	grid.
		SetRows(0).
		SetColumns(0, 10)

	grid.AddItem(chat, 0, 0, 1, 1, 0, 0, true)

	pages.AddPage("page-discussion-"+room, grid, true, false)
}
