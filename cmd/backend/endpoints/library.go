package endpoints

import (
	"mangahub/cmd/backend/db"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type addMangaToLibraryRequest struct {
	MangaID int64 `json:"manga_id"`
}

type saveReadingStatusRequest struct {
	Status string `json:"status"`
}

type saveReadingProgressRequest struct {
	CurrentChapter int `json:"current_chapter"`
}

func HandleGetLibrary(ctx *gin.Context, db *db.BackendDB) {
	id, err := GetIdFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	library, err := db.GetLibraryEntriesOfUser(*id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, library)
}

func HandleAddMangaToLibrary(ctx *gin.Context, db *db.BackendDB) {
	userId, err := GetIdFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var input addMangaToLibraryRequest

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Please specify all required fields"})
		return
	}

	if err := db.AddMangaToLibrary(*userId, input.MangaID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{})
}

func HandleSaveReadingStatus(ctx *gin.Context, db *db.BackendDB) {
	userId, err := GetIdFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mangaId, err := strconv.Atoi(ctx.Param("mangaId"))
	if err != nil || mangaId < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mangaId"})
		return
	}

	var input saveReadingStatusRequest

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Please specify all required fields"})
		return
	}

	_, err = db.UpdateMangaReadingStatus(*userId, mangaId, input.Status)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{})
}

func HandleSaveReadingProgress(ctx *gin.Context, db *db.BackendDB) {
	userId, err := GetIdFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mangaId, err := strconv.Atoi(ctx.Param("mangaId"))
	if err != nil || mangaId < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mangaId"})
		return
	}

	var input saveReadingProgressRequest

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Please specify all required fields"})
		return
	}

	_, err = db.UpdateMangaReadingProgress(*userId, mangaId, input.CurrentChapter)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{})
}
