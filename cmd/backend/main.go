package main

import (
	"log"
	"mangahub/cmd/backend/db"
	"mangahub/cmd/backend/endpoints"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	port, ok := os.LookupEnv("HTTP_PORT")
	if !ok || port == "" {
		log.Fatal("HTTP_PORT is missing or has empty value in .env")
	}

	addr := "127.0.0.1:" + port

	db := &db.BackendDB{}

	if err := db.InitBackendDB(); err != nil {
		log.Fatal(err)
	}

	defer db.Conn.Close()

	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	router.POST("/api/auth/login", func(ctx *gin.Context) {
		endpoints.HandleLogin(ctx, db)
	})

	router.POST("/api/auth/register", func(ctx *gin.Context) {
		endpoints.HandleRegister(ctx, db)
	})

	log.Println("MangaHub REST API listening at", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
