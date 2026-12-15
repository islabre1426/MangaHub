package endpoints

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mangahub/cmd/backend/catalog"
	pb "mangahub/cmd/catalog/gen"
)

func writeCatalogGRPCError(ctx *gin.Context, err error) {
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.NotFound:
			ctx.JSON(http.StatusNotFound, gin.H{"error": st.Message()})
		case codes.InvalidArgument:
			ctx.JSON(http.StatusBadRequest, gin.H{"error": st.Message()})
		case codes.Unavailable, codes.DeadlineExceeded:
			ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": "Catalog service unavailable: " + st.Message()})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": st.Message()})
		}
		return
	}

	ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": "Catalog service error: " + err.Error()})
}

func HandleGetManga(ctx *gin.Context, client pb.MangaCatalogClient) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	manga, err := catalog.CallGetManga(client, id)
	if err != nil {
		writeCatalogGRPCError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, manga)
}

func HandleSearchManga(ctx *gin.Context, client pb.MangaCatalogClient) {
	query := ctx.Query("q")
	pageReq := ctx.DefaultQuery("page", "1")
	pageSizeReq := ctx.DefaultQuery("page_size", "10")

	page, err := strconv.ParseInt(pageReq, 10, 64)
	if err != nil || page < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive number"})
		return
	}

	pageSize, err := strconv.ParseInt(pageSizeReq, 10, 64)
	if err != nil || pageSize < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be a positive number"})
		return
	}

	mangaList, err := catalog.CallSearchManga(client, query, page, pageSize)
	if err != nil {
		writeCatalogGRPCError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, mangaList)
}
