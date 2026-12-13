package main

import (
	"log"
	"mangahub/cmd/backend/db"
	"mangahub/cmd/backend/endpoints"
	"mangahub/cmd/backend/tcp"
	"mangahub/cmd/backend/udp"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "mangahub/cmd/catalog/gen"
)

func main() {
	// Initial setup
	godotenv.Load()

	httpPort, ok := os.LookupEnv("HTTP_PORT")
	if !ok || httpPort == "" {
		log.Fatal("HTTP_PORT is missing or has empty value in .env")
	}

	httpAddr := "127.0.0.1:" + httpPort

	db := &db.BackendDB{}

	if err := db.InitBackendDB(); err != nil {
		log.Fatal(err)
	}

	defer db.Conn.Close()

	grpcPort, ok := os.LookupEnv("GRPC_PORT")
	if !ok || grpcPort == "" {
		log.Fatal("GRPC_PORT is missing or has empty value in .env")
	}

	grpcAddr := "127.0.0.1:" + grpcPort

	catalogConn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}

	defer catalogConn.Close()

	catalogClient := pb.NewMangaCatalogClient(catalogConn)

	// Router setup
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Unauthenticated endpoints
	router.POST("/api/auth/login", func(ctx *gin.Context) {
		endpoints.HandleLogin(ctx, db)
	})

	router.POST("/api/auth/register", func(ctx *gin.Context) {
		endpoints.HandleRegister(ctx, db)
	})

	router.GET("/api/manga", func(ctx *gin.Context) {
		endpoints.HandleSearchManga(ctx, catalogClient)
	})

	router.GET("/api/manga/:id", func(ctx *gin.Context) {
		endpoints.HandleGetManga(ctx, catalogClient)
	})

	router.GET("/api/health", func(ctx *gin.Context) {
		endpoints.HandleHealthCheck(ctx, catalogClient)
	})

	// Authenticated endpoints
	authenticated := router.Group("/")
	authenticated.Use(endpoints.RequireAuth())
	{
		go tcp.StartTcpServer()

		subscriberHub := udp.NewSubscriberHub()
		go subscriberHub.Run()

		go udp.StartUdpServer(subscriberHub)

		discussionHub := endpoints.NewHub()
		go discussionHub.Run()

		authenticated.GET("/api/library", func(ctx *gin.Context) {
			endpoints.HandleGetLibrary(ctx, db)
		})

		authenticated.POST("/api/library", func(ctx *gin.Context) {
			endpoints.HandleAddMangaToLibrary(ctx, db)
		})

		authenticated.PUT("/api/library/:mangaId/status", func(ctx *gin.Context) {
			endpoints.HandleSaveReadingStatus(ctx, db)
		})

		authenticated.PUT("/api/library/:mangaId/progress", func(ctx *gin.Context) {
			endpoints.HandleSaveReadingProgress(ctx, db)
		})

		authenticated.POST("/api/admin/manga/:id/release", func(ctx *gin.Context) {
			endpoints.HandleMangaRelease(ctx, catalogClient, subscriberHub)
		})

		authenticated.GET("/ws", func(ctx *gin.Context) {
			endpoints.HandleWS(ctx, discussionHub)
		})
	}

	log.Println("MangaHub REST API listening at", httpAddr)
	if err := router.Run(httpAddr); err != nil {
		log.Fatal(err)
	}
}
