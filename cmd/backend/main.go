package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	router.POST("/login", HandleLogin)
	router.POST("/register", HandleRegister)

	log.Println("MangaHub REST API listening at http://127.0.0.1:8000")
	if err := router.Run("127.0.0.1:8000"); err != nil {
		log.Fatal(err)
	}
}
