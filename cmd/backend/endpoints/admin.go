package endpoints

import (
	"encoding/json"
	"fmt"
	"log"
	"mangahub/cmd/backend/catalog"
	"mangahub/cmd/backend/udp"
	pb "mangahub/cmd/catalog/gen"
	"mangahub/cmd/common"
	"net"
	"net/http"
	"os"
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if *role != "admin" {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Only admin can release new chapter"})
		return
	}

	resp, err := catalog.CallUpdateChapters(client, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	message := common.UDPMessage{
		Type:    "new_chapter",
		MangaID: id,
		Chapter: resp.NewChapter,
	}

	broadcast(message, *subscriberHub)

	ctx.JSON(http.StatusOK, gin.H{})
}

func broadcast(message common.UDPMessage, subscriberHub udp.SubscriberHub) error {
	udpPort, ok := os.LookupEnv("UDP_PORT")
	if !ok || udpPort == "" {
		log.Fatal("UDP_PORT is missing or has empty value in .env")
	}

	addr := "127.0.0.1:" + udpPort

	resolvedAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return fmt.Errorf("Failed to resolve UDP address for %s: %v", addr, err)
	}

	conn, err := net.DialUDP("udp", nil, resolvedAddr)
	if err != nil {
		return fmt.Errorf("Failed to connect to start admin UDP client: %v", err)
	}

	defer conn.Close()

	payload, err := json.Marshal(&message)
	if err != nil {
		return fmt.Errorf("Failed to encode message for UDP broadcasting: %v", err)
	}

	subscriberHub.Broadcast(conn, payload)

	return nil
}
