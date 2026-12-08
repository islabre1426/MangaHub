package catalog

import (
	"context"
	pb "mangahub/cmd/catalog/gen"
	"time"
)

var (
	timeout   = 5 * time.Second
	parentCtx = context.Background()
)

func CallGetManga(client pb.MangaCatalogClient, id int64) (*pb.Manga, error) {
	ctx, cancel := context.WithTimeout(parentCtx, timeout)

	defer cancel()

	resp, err := client.GetManga(ctx, &pb.GetMangaRequest{Id: id})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func CallSearchManga(client pb.MangaCatalogClient, query string, page int64, pageSize int64) (*pb.MangaList, error) {
	ctx, cancel := context.WithTimeout(parentCtx, timeout)

	defer cancel()

	resp, err := client.SearchManga(ctx, &pb.SearchMangaRequest{
		TitleQuery: query,
		Page:       page,
		PageSize:   pageSize,
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func CallUpdateChapters(client pb.MangaCatalogClient, mangaId int64, numOfChapters int64) (*pb.Empty, error) {
	ctx, cancel := context.WithTimeout(parentCtx, timeout)

	defer cancel()

	resp, err := client.UpdateChapters(ctx, &pb.UpdateChaptersRequest{
		MangaId:       mangaId,
		NumOfChapters: numOfChapters,
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}
