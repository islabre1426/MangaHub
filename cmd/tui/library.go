package main

import (
	"fmt"
	pb "mangahub/cmd/catalog/gen"
	"mangahub/cmd/common"
	"net/http"
	"slices"
	"strconv"

	"github.com/rivo/tview"
)

type progressUpdateResponse struct {
	Version int `json:"version"`
}

var status = []string{
	"plan-to-read",
	"reading",
	"completed",
}

func NewLibraryPage(app *tview.Application, pages *tview.Pages, api *API, state *State) {
	flex := tview.NewFlex()

	header := tview.NewGrid()
	header.SetRows(0).SetColumns(0, 0, 0)

	flex.SetDirection(tview.FlexColumnCSS)
	flex.AddItem(header, 0, 1, false)

	header.
		AddItem(tview.NewTextView().SetText("Manga"), 0, 0, 1, 1, 0, 0, false).
		AddItem(tview.NewTextView().SetText("Status"), 0, 1, 1, 1, 0, 0, false).
		AddItem(tview.NewTextView().SetText("Chapter"), 0, 2, 1, 1, 0, 0, false)

	library := []*common.UserLibrary{}

	apiErr := api.CallAPI(http.MethodGet, "/api/library", nil, library, state.Token)
	if apiErr != nil {
		ShowPopupWidget(app, pages, "Failed to get library entries: "+apiErr.Error, flex)
		return
	}

	for _, e := range library {
		manga := pb.Manga{}

		mangaId := strconv.FormatInt(e.MangaID, 10)

		apiErr := api.CallAPI(http.MethodGet, "/api/library/"+mangaId, nil, &manga, "")
		if apiErr != nil {
			ShowPopupWidget(app, pages, fmt.Sprintf("Failed to get manga id %d: %v", e.MangaID, apiErr.Error), flex)
			return
		}

		statusDropdown := tview.NewDropDown()

		statusDropdown.SetOptions(status, func(text string, _ int) {
			if err := sendProgressUpdate(e.MangaID, e.CurrentChapter, text, api, state); err != nil {
				ShowPopupWidget(app, pages, err.Error(), flex)
				return
			}
		})

		statusDropdown.SetCurrentOption(slices.Index(status, e.Status))

		chapterChange := tview.NewGrid()
		chapterDecrement := tview.NewButton("-")
		chapterCurrent := tview.NewTextView()
		chapterIncrement := tview.NewButton("+")

		chapterDecrement.SetSelectedFunc(func() {
			newChapter := e.CurrentChapter - 1

			if err := sendProgressUpdate(e.MangaID, newChapter, e.Status, api, state); err != nil {
				ShowPopupWidget(app, pages, err.Error(), flex)
				return
			}

			chapterCurrent.SetText(strconv.FormatInt(int64(newChapter), 10))
		})

		chapterIncrement.SetSelectedFunc(func() {
			newChapter := e.CurrentChapter + 1

			if err := sendProgressUpdate(e.MangaID, newChapter, e.Status, api, state); err != nil {
				ShowPopupWidget(app, pages, err.Error(), flex)
				return
			}

			chapterCurrent.SetText(strconv.FormatInt(int64(newChapter), 10))
		})

		chapterChange.SetRows(0).SetColumns(3, 0, 3)

		chapterChange.
			AddItem(chapterDecrement, 0, 0, 1, 1, 0, 0, false).
			AddItem(chapterCurrent, 0, 1, 1, 1, 0, 0, false).
			AddItem(chapterIncrement, 0, 2, 1, 1, 0, 0, false)

		go readProgressUpdate(statusDropdown, chapterCurrent, state)

		entry := tview.NewGrid()
		entry.SetRows(0).SetColumns(0, 0, 0)
		entry.
			AddItem(tview.NewTextView().SetText(manga.GetTitle()), 0, 0, 1, 1, 0, 0, false).
			AddItem(statusDropdown, 0, 1, 1, 1, 0, 0, false).
			AddItem(chapterChange, 0, 2, 1, 1, 0, 0, false)

		flex.AddItem(entry, 0, 1, false)
	}

	pages.AddPage("page-library", flex, true, false)
}

func readProgressUpdate(statusDropdown *tview.DropDown, chapterIndicator *tview.TextView, state *State) error {
	for {
		message, err := ReadProgressUpdate(state.TCPConn)
		if err != nil {
			return err
		}

		statusDropdown.SetCurrentOption(slices.Index(status, message.Status))
		chapterIndicator.SetText(strconv.FormatInt(int64(message.Chapter), 10))
	}
}

func sendProgressUpdate(mangaId int64, chapter int, status string, api *API, state *State) error {
	var apiErr *APIError
	response := progressUpdateResponse{}

	if chapter > 0 {
		endpoint := "/api/library/" + strconv.FormatInt(mangaId, 10) + "/progress"

		request := common.SaveReadingProgressRequest{
			CurrentChapter: chapter,
		}

		apiErr = api.CallAPI(http.MethodPut, endpoint, &request, &response, state.Token)
	}

	if apiErr != nil {
		return fmt.Errorf("Failed to update progress for manga id %d: %v", mangaId, apiErr.Error)
	}

	message := common.TCPProgressMessage{
		Type:    "progress_updated",
		MangaID: mangaId,
		Chapter: chapter,
		Status:  status,
		Version: response.Version,
	}

	if err := SendProgressUpdate(state.TCPConn, message); err != nil {
		return fmt.Errorf("Failed to send TCP progress update for manga id %d: %v", mangaId, err.Error())
	}

	return nil
}
