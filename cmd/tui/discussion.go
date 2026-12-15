package main

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func NewDiscussionPage(app *tview.Application, pages *tview.Pages, api *API, state *State) {
	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	list := tview.NewList()

	for i, r := range Rooms {
		room := r // capture loop variable
		shortcut := rune('1' + i)
		if i >= 9 {
			shortcut = 0
		}

		list.AddItem(room, "Join discussion room", shortcut, func() {
			if state.Token == "" {
				ShowPopupWidget(app, pages, "Error: Login is required to enter discussion", flex)
				return
			}

			if state.WSConn != nil {
				DisconnectChat(state)
			}

			messagesView := NewChatPage(room, app, pages, state)
			ConnectChat(room, api, messagesView, app, pages, state)
			pages.SwitchToPage("page-discussion-" + room)
		})
	}

	flex.AddItem(list, 0, 1, true)
	pages.AddPage("page-discussion", flex, true, false)
}

func NewChatPage(room string, app *tview.Application, pages *tview.Pages, state *State) *tview.TextView {
	pageName := "page-discussion-" + room

	chat := tview.NewGrid().SetRows(1, 0, 1).SetColumns(0)
	leaveButton := tview.NewButton("Leave room (" + room + ")")
	messages := tview.NewTextView().SetDynamicColors(true).SetScrollable(true)
	messageBox := tview.NewInputField().SetLabel("Message: ")

	leaveButton.SetSelectedFunc(func() {
		if state.WSConn != nil {
			DisconnectChat(state)
		}
		pages.SwitchToPage("page-discussion")
		pages.RemovePage(pageName)
	})

	messageBox.SetDoneFunc(func(key tcell.Key) {
		if key != tcell.KeyEnter {
			return
		}
		text := messageBox.GetText()
		if text == "" {
			return
		}
		SendChatMessage(room, text, chat, app, pages, state)
		messageBox.SetText("")
	})

	chat.
		AddItem(leaveButton, 0, 0, 1, 1, 0, 0, false).
		AddItem(messages, 1, 0, 1, 1, 0, 0, false).
		AddItem(messageBox, 2, 0, 1, 1, 0, 0, true)

	pages.AddPage(pageName, chat, true, false)
	return messages
}
