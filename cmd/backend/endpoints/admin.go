package endpoints

import (
	"mangahub/cmd/backend/catalog"
	pb "mangahub/cmd/catalog/gen"
	"net/http"

	"github.com/gin-gonic/gin"
)

type mangaReleaseRequest struct {
	MangaID       int64 `json:"manga_id"`
	NumOfChapters int64 `json:"num_of_chapters"`
}

func HandleMangaRelease(ctx *gin.Context, client pb.MangaCatalogClient) {
	role, err := GetRoleFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if *role != "admin" {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "User is not admin"})
		return
	}

	var input mangaReleaseRequest

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Please specify all required fields"})
		return
	}

	_, err = catalog.CallUpdateChapters(client, input.MangaID, input.NumOfChapters)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{})
}
