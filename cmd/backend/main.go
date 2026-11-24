package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	db := &BackendDB{}
	db.InitBackendDB()

	godotenv.Load()

	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	router.POST("/api/auth/login", func(ctx *gin.Context) {
		HandleLogin(ctx, db)
	})

	router.POST("/api/auth/register", func(ctx *gin.Context) {
		HandleRegister(ctx, db)
	})

	log.Println("MangaHub REST API listening at http://127.0.0.1:8000")
	if err := router.Run("127.0.0.1:8000"); err != nil {
		log.Fatal(err)
	}
}
