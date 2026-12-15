package endpoints

import (
	"mangahub/cmd/backend/db"
	"mangahub/cmd/common"
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
)

type addMangaToLibraryRequest struct {
	MangaID int64 `json:"manga_id" binding:"required"`
}

var validLibraryStatuses = []string{
	"plan-to-read",
	"reading",
	"completed",
}

func HandleGetLibrary(ctx *gin.Context, database *db.BackendDB) {
	userID, err := GetIdFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	library, err := database.GetLibraryEntriesOfUser(*userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, library)
}

func HandleAddMangaToLibrary(ctx *gin.Context, database *db.BackendDB) {
	userID, err := GetIdFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var input addMangaToLibraryRequest
	if err := ctx.ShouldBindJSON(&input); err != nil || input.MangaID < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Valid manga_id is required"})
		return
	}

	if err := database.AddMangaToLibrary(*userID, input.MangaID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{})
}

func HandleSaveReadingProgress(ctx *gin.Context, database *db.BackendDB) {
	userID, err := GetIdFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	mangaID, err := strconv.ParseInt(ctx.Param("mangaId"), 10, 64)
	if err != nil || mangaID < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mangaId"})
		return
	}

	var input common.SaveReadingProgressRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Please specify all required fields"})
		return
	}

	if input.CurrentChapter < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "current_chapter must be >= 0"})
		return
	}

	if input.Status != "" && !slices.Contains(validLibraryStatuses, input.Status) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reading status"})
		return
	}

	if input.Status != "" {
		if _, err := database.UpdateMangaReadingStatus(*userID, int(mangaID), input.Status); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	version, err := database.UpdateMangaReadingProgress(*userID, int(mangaID), input.CurrentChapter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"version": version})
}
