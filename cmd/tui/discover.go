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

type addMangaToLibraryRequest struct {
	MangaID int64 `json:"manga_id"`
}

func ShowMangaList(query string, page int64, pageSize int64, discoverGrid *tview.Grid, app *tview.Application, pages *tview.Pages, api *API, state *State) (*tview.List, error) {
	var mangaList pb.MangaList

	list := tview.NewList()

	reqUrl := "/api/manga?q=" + url.QueryEscape(query) + "&page=" + url.QueryEscape(strconv.FormatInt(page, 10)) + "&page_size=" + url.QueryEscape(strconv.FormatInt(pageSize, 10))

	apiErr := api.CallAPI(http.MethodGet, reqUrl, nil, &mangaList, "")
	if apiErr != nil {
		return nil, fmt.Errorf("Failed to search manga: %v", apiErr.Error)
	}

	mangas := mangaList.GetMangas()

	for index, manga := range mangas {
		mangaId := manga.Id

		list.AddItem(manga.GetTitle(), "", rune(index), func() {
			mangaInfo, err := ShowManga(mangaId, app, pages, api, state)
			if err != nil {
				ShowPopupWidget(app, pages, err.Error(), list)
				return
			}

			discoverGrid.AddItem(mangaInfo, 0, 1, 1, 1, 0, 0, true)
		})
	}

	return list, nil
}

func ShowManga(mangaId int64, app *tview.Application, pages *tview.Pages, api *API, state *State) (*tview.Grid, error) {
	manga := pb.Manga{}

	grid := tview.NewGrid()
	mangaInfo := tview.NewTextView()
	addToLibraryButton := tview.NewButton("Add to Library")

	grid.
		SetRows(0, 3).
		SetColumns(0)

	apiErr := api.CallAPI(http.MethodGet, "/api/manga/"+strconv.FormatInt(mangaId, 10), nil, &manga, "")
	if apiErr != nil {
		return nil, fmt.Errorf("Failed to get manga id %d: %v", mangaId, apiErr.Error)
	}

	mangaInfo.
		SetDynamicColors(true).
		SetText(fmt.Sprintf("[green]Title[white]: %s\n[green]Author[white]: %s\n[green]Genres[white]: %s\n[green]Status[white]: %s\n[green]Total Chapters[white]: %d\n[green]Description[white]: %s\n", manga.GetTitle(), manga.GetAuthor(), manga.GetGenres(), manga.GetStatus(), manga.GetTotalChapters(), manga.GetDescription()))

	addToLibraryButton.SetSelectedFunc(func() {
		if err := AddMangaToLibrary(mangaId, api, state); err != nil {
			ShowPopupWidget(app, pages, err.Error(), grid)
			return
		}
	})

	grid.
		AddItem(mangaInfo, 0, 0, 1, 1, 0, 0, false).
		AddItem(addToLibraryButton, 1, 0, 1, 1, 0, 0, false)

	return grid, nil
}

func AddMangaToLibrary(mangaId int64, api *API, state *State) error {
	req := addMangaToLibraryRequest{
		MangaID: mangaId,
	}

	apiErr := api.CallAPI(http.MethodPost, "/api/library", req, nil, state.Token)
	if apiErr != nil {
		return fmt.Errorf("Failed to add manga to library: %v", apiErr.Error)
	}

	return nil
}

func NewDiscoverPage(app *tview.Application, pages *tview.Pages, api *API, state *State) {
	grid := tview.NewGrid()
	searchBox := tview.NewInputField()

	searchGrid := tview.NewGrid()

	grid.
		SetRows(0).
		SetColumns(0, 0).
		SetBorders(true)

	searchGrid.
		SetRows(1, 0).
		SetColumns(0)

	searchBox.
		SetLabel("Search Manga: ").
		SetFieldWidth(0).
		SetDoneFunc(func(_ tcell.Key) {
			mangaList, err := ShowMangaList(searchBox.GetText(), 1, 10, grid, app, pages, api, state)
			if err != nil {
				ShowPopupWidget(app, pages, err.Error(), grid)
				return
			}

			searchGrid.AddItem(mangaList, 1, 0, 1, 1, 0, 0, true)
		})

	searchGrid.AddItem(searchBox, 0, 0, 1, 1, 0, 0, true)

	grid.AddItem(searchGrid, 0, 0, 1, 1, 0, 0, true)

	pages.AddPage("page-discover", grid, true, false)
}
