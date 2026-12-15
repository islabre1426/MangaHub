package endpoints

import (
	"encoding/json"
	"fmt"
	"log"
	"mangahub/cmd/backend/catalog"
	"mangahub/cmd/backend/udp"
	pb "mangahub/cmd/catalog/gen"
	"mangahub/cmd/common"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func HandleMangaRelease(ctx *gin.Context, client pb.MangaCatalogClient, subscriberHub *udp.SubscriberHub) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	role, err := GetRoleFromGinContext(ctx)
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	if *role != "admin" {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Only admin can release new chapter"})
		return
	}

	resp, err := catalog.CallUpdateChapters(client, id)
	if err != nil {
		writeCatalogGRPCError(ctx, err)
		return
	}

	// Fetch manga details via gRPC so UDP notification uses MangaTitle instead of MangaID
	mangaTitle := fmt.Sprintf("Manga #%d", id)
	if manga, mErr := catalog.CallGetManga(client, id); mErr == nil && manga.GetTitle() != "" {
		mangaTitle = manga.GetTitle()
	}

	message := common.UDPMessage{
		Type:       "new_chapter",
		MangaTitle: mangaTitle,
		Chapter:    int(resp.GetNewChapter()),
	}

	if subscriberHub != nil {
		if err := broadcastUDP(message, subscriberHub); err != nil {
			log.Printf("UDP broadcast warning: %v", err)
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"manga_id":    id,
		"manga_title": mangaTitle,
		"chapter":     message.Chapter,
	})
}

func broadcastUDP(message common.UDPMessage, subscriberHub *udp.SubscriberHub) error {
	payload, err := json.Marshal(&message)
	if err != nil {
		return fmt.Errorf("failed to encode UDP message: %v", err)
	}

	subscriberHub.Broadcast(payload)
	return nil
}
