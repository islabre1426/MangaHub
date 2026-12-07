package endpoints

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"mangahub/cmd/backend/catalog"
	pb "mangahub/cmd/catalog/gen"
)

func HandleGetManga(ctx *gin.Context, client pb.MangaCatalogClient) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	manga, err := catalog.CallGetManga(client, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, manga)
}

func HandleSearchManga(ctx *gin.Context, client pb.MangaCatalogClient) {
	query := ctx.Query("q")
	pageReq := ctx.Query("page")
	pageSizeReq := ctx.Query("page_size")

	if pageReq == "" {
		pageReq = "1"
	}

	if pageSizeReq == "" {
		pageSizeReq = "10"
	}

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
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, mangaList)
}
