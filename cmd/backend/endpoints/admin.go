package endpoints

import (
	"mangahub/cmd/backend/catalog"
	pb "mangahub/cmd/catalog/gen"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func HandleMangaRelease(ctx *gin.Context, client pb.MangaCatalogClient) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	role, err := GetRoleFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if *role != "admin" {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Only admin can release new chapter"})
		return
	}

	_, err = catalog.CallUpdateChapters(client, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{})
}
