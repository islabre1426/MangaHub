package catalog

import (
	"context"
	"fmt"
	pb "mangahub/cmd/catalog/gen"
	"os"
	"strconv"
	"time"
)

const defaultRPCTimeout = 2 * time.Second

func getRPCTimeout() time.Duration {
	if raw := os.Getenv("GRPC_TIMEOUT_MS"); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms > 0 {
			return time.Duration(ms) * time.Millisecond
		}
	}
	return defaultRPCTimeout
}

func withCatalogTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), getRPCTimeout())
}

func CallGetManga(client pb.MangaCatalogClient, id int64) (*pb.Manga, error) {
	if client == nil {
		return nil, fmt.Errorf("catalog gRPC client is nil")
	}

	ctx, cancel := withCatalogTimeout()
	defer cancel()

	resp, err := client.GetManga(ctx, &pb.GetMangaRequest{Id: id})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func CallSearchManga(client pb.MangaCatalogClient, query string, page int64, pageSize int64) (*pb.MangaList, error) {
	if client == nil {
		return nil, fmt.Errorf("catalog gRPC client is nil")
	}

	ctx, cancel := withCatalogTimeout()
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

func CallUpdateChapters(client pb.MangaCatalogClient, mangaID int64) (*pb.UpdateChaptersResponse, error) {
	if client == nil {
		return nil, fmt.Errorf("catalog gRPC client is nil")
	}

	ctx, cancel := withCatalogTimeout()
	defer cancel()

	resp, err := client.UpdateChapters(ctx, &pb.UpdateChaptersRequest{MangaId: mangaID})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func CallPing(client pb.MangaCatalogClient) (*pb.Empty, error) {
	if client == nil {
		return nil, fmt.Errorf("catalog gRPC client is nil")
	}

	ctx, cancel := withCatalogTimeout()
	defer cancel()

	resp, err := client.Ping(ctx, &pb.Empty{})
	if err != nil {
		return nil, err
	}

	return resp, nil
}
