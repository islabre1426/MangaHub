package endpoints

import (
	"encoding/json"
	"log"
	"mangahub/cmd/backend/db"
	"mangahub/cmd/backend/tcp"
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

func HandleSaveReadingProgress(ctx *gin.Context, database *db.BackendDB, sessionHub *tcp.SessionHub) {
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

	broadcastStatus := input.Status
	if broadcastStatus == "" {
		if entry, gErr := database.GetLibraryEntry(*userID, int(mangaID)); gErr == nil && entry != nil {
			broadcastStatus = entry.Status
		}
	}

	if sessionHub != nil {
		if username, uErr := GetUsernameFromGinContext(ctx); uErr == nil && *username != "" {
			event := common.TCPProgressMessage{
				Type:    "progress_updated",
				MangaID: mangaID,
				Chapter: input.CurrentChapter,
				Status:  broadcastStatus,
				Version: *version,
			}

			if payload, mErr := json.Marshal(&event); mErr == nil {
				sessionHub.Broadcast(*username, string(payload))
			}
		} else if uErr != nil {
			log.Printf("Failed to resolve username for TCP progress broadcast: %v", uErr)
		}
	}

	ctx.JSON(http.StatusOK, gin.H{"version": version})
}
