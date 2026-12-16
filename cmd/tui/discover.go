package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	pb "mangahub/cmd/catalog/gen"
)

const defaultDiscoverPageSize int64 = 10

type addMangaToLibraryRequest struct {
	MangaID int64 `json:"manga_id"`
}

func computeTotalPages(total int64, pageSize int64) int64 {
	if pageSize < 1 {
		pageSize = defaultDiscoverPageSize
	}

	if total <= 0 {
		return 1
	}

	return (total + pageSize - 1) / pageSize
}

func ShowMangaList(query string, page int64, pageSize int64, discoverGrid *tview.Grid, app *tview.Application, pages *tview.Pages, api *API, state *State) (*tview.List, int64, error) {
	if page < 1 {
		page = 1
	}

	if pageSize < 1 {
		pageSize = defaultDiscoverPageSize
	}

	var mangaList pb.MangaList
	list := tview.NewList()

	reqUrl := "/api/manga?q=" + url.QueryEscape(query) +
		"&page=" + url.QueryEscape(strconv.FormatInt(page, 10)) +
		"&page_size=" + url.QueryEscape(strconv.FormatInt(pageSize, 10))

	if apiErr := api.CallAPI(http.MethodGet, reqUrl, nil, &mangaList, ""); apiErr != nil {
		return nil, 1, fmt.Errorf("failed to search manga: %v", apiErr.Error)
	}

	totalPages := computeTotalPages(mangaList.GetTotal(), pageSize)
	mangas := mangaList.GetMangas()
	if len(mangas) == 0 {
		list.AddItem("No manga found", "Try another search query or page", 0, nil)
		return list, totalPages, nil
	}

	for index, manga := range mangas {
		mangaID := manga.Id
		shortcut := rune('1' + index)
		if index >= 9 {
			shortcut = 0
		}

		list.AddItem(manga.GetTitle(), manga.GetAuthor(), shortcut, func() {
			mangaInfo, err := ShowManga(mangaID, app, pages, api, state)
			if err != nil {
				ShowPopupWidget(app, pages, err.Error(), list)
				return
			}
			discoverGrid.AddItem(mangaInfo, 0, 1, 1, 1, 0, 0, true)
		})
	}

	return list, totalPages, nil
}

func ShowManga(mangaID int64, app *tview.Application, pages *tview.Pages, api *API, state *State) (*tview.Grid, error) {
	var manga pb.Manga

	grid := tview.NewGrid().SetRows(0, 3).SetColumns(0)
	mangaInfo := tview.NewTextView().SetDynamicColors(true)
	addToLibraryButton := tview.NewButton("Add to Library")

	if apiErr := api.CallAPI(http.MethodGet, "/api/manga/"+strconv.FormatInt(mangaID, 10), nil, &manga, ""); apiErr != nil {
		return nil, fmt.Errorf("failed to get manga id %d: %v", mangaID, apiErr.Error)
	}

	mangaInfo.SetText(fmt.Sprintf(
		"[green]Title[white]: %s\n[green]Author[white]: %s\n[green]Genres[white]: %s\n[green]Status[white]: %s\n[green]Total Chapters[white]: %d\n[green]Description[white]: %s\n",
		manga.GetTitle(),
		manga.GetAuthor(),
		manga.GetGenres(),
		manga.GetStatus(),
		manga.GetTotalChapters(),
		manga.GetDescription(),
	))

	addToLibraryButton.SetSelectedFunc(func() {
		if state.Token == "" {
			ShowPopupWidget(app, pages, "Please log in to add manga to your library", grid)
			return
		}
		if err := AddMangaToLibrary(mangaID, api, state); err != nil {
			ShowPopupWidget(app, pages, err.Error(), grid)
			return
		}
		NewLibraryPage(app, pages, api, state)
		ShowPopupWidget(app, pages, "Added to library!", grid)
	})

	grid.
		AddItem(mangaInfo, 0, 0, 1, 1, 0, 0, false).
		AddItem(addToLibraryButton, 1, 0, 1, 1, 0, 0, true)

	return grid, nil
}

func AddMangaToLibrary(mangaID int64, api *API, state *State) error {
	req := addMangaToLibraryRequest{
		MangaID: mangaID,
	}
	if apiErr := api.CallAPI(http.MethodPost, "/api/library", req, nil, state.Token); apiErr != nil {
		return fmt.Errorf("failed to add manga to library: %v", apiErr.Error)
	}
	return nil
}

func NewDiscoverPage(app *tview.Application, pages *tview.Pages, api *API, state *State) {
	var currentPage int64 = 1
	var totalPages int64 = 1
	pageSize := defaultDiscoverPageSize

	grid := tview.NewGrid().SetRows(0).SetColumns(0, 0).SetBorders(true)
	searchGrid := tview.NewGrid().SetRows(1, 0, 1).SetColumns(0)
	searchBox := tview.NewInputField().SetLabel("Search Manga: ").SetFieldWidth(0)

	prevButton := tview.NewButton("< Prev")
	pageLabel := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true).
		SetText("[yellow]Page 1/1")
	nextButton := tview.NewButton("Next >")

	paginationBar := tview.NewFlex().SetDirection(tview.FlexColumn)
	paginationBar.
		AddItem(prevButton, 0, 1, false).
		AddItem(pageLabel, 0, 1, false).
		AddItem(nextButton, 0, 1, false)

	var currentList *tview.List

	loadPage := func(targetPage int64, focusList bool) {
		if targetPage < 1 {
			targetPage = 1
		}
		if targetPage > totalPages {
			targetPage = totalPages
		}

		mangaList, fetchedTotalPages, err := ShowMangaList(searchBox.GetText(), targetPage, pageSize, grid, app, pages, api, state)
		if err != nil {
			ShowPopupWidget(app, pages, err.Error(), searchBox)
			return
		}

		totalPages = fetchedTotalPages
		if targetPage > totalPages {
			targetPage = totalPages
		}
		currentPage = targetPage
		pageLabel.SetText(fmt.Sprintf("[yellow]Page %d/%d", currentPage, totalPages))

		if currentList != nil {
			searchGrid.RemoveItem(currentList)
		}
		currentList = mangaList
		searchGrid.AddItem(currentList, 1, 0, 1, 1, 0, 0, focusList)

		if focusList {
			app.SetFocus(currentList)
		}
	}

	searchBox.SetDoneFunc(func(_ tcell.Key) {
		loadPage(1, true)
	})

	prevButton.SetSelectedFunc(func() {
		if currentPage > 1 {
			loadPage(currentPage-1, false)
		}
	})

	nextButton.SetSelectedFunc(func() {
		if currentPage < totalPages {
			loadPage(currentPage+1, false)
		}
	})

	searchGrid.AddItem(searchBox, 0, 0, 1, 1, 0, 0, true)
	searchGrid.AddItem(paginationBar, 2, 0, 1, 1, 0, 0, false)
	grid.AddItem(searchGrid, 0, 0, 1, 1, 0, 0, true)

	pages.AddPage("page-discover", grid, true, false)
}
