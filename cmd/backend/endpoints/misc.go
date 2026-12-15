package endpoints

import (
	"mangahub/cmd/backend/catalog"
	pb "mangahub/cmd/catalog/gen"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleHealthCheck(ctx *gin.Context, client pb.MangaCatalogClient) {
	_, err := catalog.CallPing(client)
	if err != nil {
		ctx.JSON(http.StatusServiceUnavailable, gin.H{
			"backend": true,
			"catalog": false,
			"error":   "Catalog not available",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"backend": true,
		"catalog": true,
	})
}
