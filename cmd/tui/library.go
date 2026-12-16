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

type libraryRowWidgets struct {
	statusDropdown   *tview.DropDown
	chapterIndicator *tview.TextView
	maxChapters      int
	entry            *common.UserLibrary
}

var statusOptions = []string{
	"plan-to-read",
	"reading",
	"completed",
}

func NewLibraryPage(app *tview.Application, pages *tview.Pages, api *API, state *State) {
	flex := tview.NewFlex().SetDirection(tview.FlexRow)

	header := tview.NewGrid().SetRows(1).SetColumns(0, 0, 0)
	header.
		AddItem(tview.NewTextView().SetText("[yellow]Manga").SetDynamicColors(true), 0, 0, 1, 1, 0, 0, false).
		AddItem(tview.NewTextView().SetText("[yellow]Status").SetDynamicColors(true), 0, 1, 1, 1, 0, 0, false).
		AddItem(tview.NewTextView().SetText("[yellow]Chapter").SetDynamicColors(true), 0, 2, 1, 1, 0, 0, false)
	flex.AddItem(header, 1, 0, false)

	var library []*common.UserLibrary
	if apiErr := api.CallAPI(http.MethodGet, "/api/library", nil, &library, state.Token); apiErr != nil {
		ShowPopupWidget(app, pages, "Failed to get library entries: "+apiErr.Error, flex)
		return
	}

	rowWidgets := make(map[int64]*libraryRowWidgets)

	for _, item := range library {
		e := item
		var manga pb.Manga
		mangaIDStr := strconv.FormatInt(e.MangaID, 10)

		if apiErr := api.CallAPI(http.MethodGet, "/api/manga/"+mangaIDStr, nil, &manga, state.Token); apiErr != nil {
			ShowPopupWidget(app, pages, fmt.Sprintf("Failed to get manga id %d: %v", e.MangaID, apiErr.Error), flex)
			return
		}

		maxChapters := int(manga.GetTotalChapters())

		chapterDecrement := tview.NewButton("-")
		chapterCurrent := tview.NewTextView().
			SetTextAlign(tview.AlignCenter).
			SetText(formatChapterIndicator(e.CurrentChapter, maxChapters))
		chapterIncrement := tview.NewButton("+")

		statusDropdown := tview.NewDropDown()
		statusDropdown.SetOptions(statusOptions, nil)
		if idx := slices.Index(statusOptions, e.Status); idx >= 0 {
			statusDropdown.SetCurrentOption(idx)
		}

		statusDropdown.SetSelectedFunc(func(text string, _ int) {
			if text == e.Status {
				return
			}

			previousStatus := e.Status
			e.Status = text

			if err := sendProgressUpdate(e.MangaID, e.CurrentChapter, text, maxChapters, api, state); err != nil {
				e.Status = previousStatus
				ShowPopupWidget(app, pages, err.Error(), flex)
				return
			}
		})

		chapterDecrement.SetSelectedFunc(func() {
			previousChapter := e.CurrentChapter
			newChapter := previousChapter - 1

			e.CurrentChapter = newChapter
			chapterCurrent.SetText(formatChapterIndicator(newChapter, maxChapters))

			if err := sendProgressUpdate(e.MangaID, newChapter, e.Status, maxChapters, api, state); err != nil {
				e.CurrentChapter = previousChapter
				chapterCurrent.SetText(formatChapterIndicator(previousChapter, maxChapters))
				ShowPopupWidget(app, pages, err.Error(), flex)
				return
			}
		})

		chapterIncrement.SetSelectedFunc(func() {
			previousChapter := e.CurrentChapter
			newChapter := previousChapter + 1

			e.CurrentChapter = newChapter
			chapterCurrent.SetText(formatChapterIndicator(newChapter, maxChapters))

			if err := sendProgressUpdate(e.MangaID, newChapter, e.Status, maxChapters, api, state); err != nil {
				e.CurrentChapter = previousChapter
				chapterCurrent.SetText(formatChapterIndicator(previousChapter, maxChapters))
				ShowPopupWidget(app, pages, err.Error(), flex)
				return
			}
		})

		chapterChange := tview.NewGrid().SetRows(1).SetColumns(3, 0, 3)
		chapterChange.
			AddItem(chapterDecrement, 0, 0, 1, 1, 0, 0, false).
			AddItem(chapterCurrent, 0, 1, 1, 1, 0, 0, false).
			AddItem(chapterIncrement, 0, 2, 1, 1, 0, 0, false)

		rowWidgets[e.MangaID] = &libraryRowWidgets{
			statusDropdown:   statusDropdown,
			chapterIndicator: chapterCurrent,
			maxChapters:      maxChapters,
			entry:            e,
		}

		entry := tview.NewGrid().SetRows(1).SetColumns(0, 0, 0)
		entry.
			AddItem(tview.NewTextView().SetText(manga.GetTitle()), 0, 0, 1, 1, 0, 0, false).
			AddItem(statusDropdown, 0, 1, 1, 1, 0, 0, false).
			AddItem(chapterChange, 0, 2, 1, 1, 0, 0, false)

		flex.AddItem(entry, 1, 0, false)
	}

	go listenTCPProgressUpdates(app, rowWidgets, state)

	pages.AddPage("page-library", flex, true, false)
}

func listenTCPProgressUpdates(app *tview.Application, rowWidgets map[int64]*libraryRowWidgets, state *State) {
	for {
		if state.TCPConn == nil {
			return
		}

		message, err := ReadProgressUpdate(state.TCPConn)
		if err != nil {
			return
		}

		app.QueueUpdateDraw(func() {
			target, ok := rowWidgets[message.MangaID]
			if !ok {
				return
			}

			target.entry.CurrentChapter = message.Chapter
			target.chapterIndicator.SetText(formatChapterIndicator(message.Chapter, target.maxChapters))

			if message.Status != "" && message.Status != target.entry.Status {
				target.entry.Status = message.Status
				if idx := slices.Index(statusOptions, message.Status); idx >= 0 {
					target.statusDropdown.SetCurrentOption(idx)
				}
			}
		})
	}
}

func sendProgressUpdate(mangaID int64, chapter int, status string, maxChapters int, api *API, state *State) error {
	if chapter < 0 || (maxChapters > 0 && chapter > maxChapters) {
		return fmt.Errorf("chapter must be between 0 and %d", maxChapters)
	}

	endpoint := "/api/library/" + strconv.FormatInt(mangaID, 10) + "/progress"
	request := common.SaveReadingProgressRequest{
		CurrentChapter: chapter,
		Status:         status,
	}
	var response progressUpdateResponse

	if apiErr := api.CallAPI(http.MethodPut, endpoint, &request, &response, state.Token); apiErr != nil {
		return fmt.Errorf("failed to update progress for manga id %d: %v", mangaID, apiErr.Error)
	}

	return nil
}

func formatChapterIndicator(current int, maxChapters int) string {
	if maxChapters > 0 {
		return fmt.Sprintf("%d/%d", current, maxChapters)
	}
	return strconv.Itoa(current)
}
