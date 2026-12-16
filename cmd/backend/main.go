package main

import (
	"log"
	"mangahub/cmd/backend/db"
	"mangahub/cmd/backend/endpoints"
	"mangahub/cmd/backend/tcp"
	"mangahub/cmd/backend/udp"
	pb "mangahub/cmd/catalog/gen"
	"net"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	_ = godotenv.Load()

	httpPort, ok := os.LookupEnv("HTTP_PORT")
	if !ok || httpPort == "" {
		httpPort = "8080"
	}
	httpAddr := "127.0.0.1:" + httpPort

	grpcPort, ok := os.LookupEnv("GRPC_PORT")
	if !ok || grpcPort == "" {
		grpcPort = "9092"
	}
	grpcAddr := "127.0.0.1:" + grpcPort

	udpPort, ok := os.LookupEnv("UDP_PORT")
	if !ok || udpPort == "" {
		udpPort = "9091"
	}
	udpAddr := "127.0.0.1:" + udpPort

	database := &db.BackendDB{}
	if err := database.InitBackendDB(); err != nil {
		log.Fatal(err)
	}
	if database.Conn != nil {
		defer database.Conn.Close()
	}

	catalogConn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer catalogConn.Close()

	catalogClient := pb.NewMangaCatalogClient(catalogConn)

	sessionHub := tcp.NewSessionHub()
	go sessionHub.Run()
	go tcp.StartTcpServer(sessionHub)

	resolvedUDPAddr, err := net.ResolveUDPAddr("udp", udpAddr)
	if err != nil {
		log.Fatal(err)
	}
	udpConn, err := net.ListenUDP("udp", resolvedUDPAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer udpConn.Close()

	subscriberHub := udp.NewSubscriberHub(udpConn)
	go subscriberHub.Run()
	go udp.StartUdpServer(udpConn, subscriberHub)

	discussionHub := endpoints.NewHub()
	go discussionHub.Run()

	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Unauthenticated endpoints
	router.POST("/api/auth/login", func(ctx *gin.Context) {
		endpoints.HandleLogin(ctx, database)
	})
	router.POST("/api/auth/register", func(ctx *gin.Context) {
		endpoints.HandleRegister(ctx, database)
	})
	router.GET("/api/manga", func(ctx *gin.Context) {
		endpoints.HandleSearchManga(ctx, catalogClient)
	})
	router.GET("/api/manga/:id", func(ctx *gin.Context) {
		endpoints.HandleGetManga(ctx, catalogClient)
	})
	router.GET("/api/health", func(ctx *gin.Context) {
		endpoints.HandleHealthCheck(ctx, catalogClient, udpConn)
	})

	// Authenticated endpoints
	authenticated := router.Group("/")
	authenticated.Use(endpoints.RequireAuth())
	{
		authenticated.GET("/api/library", func(ctx *gin.Context) {
			endpoints.HandleGetLibrary(ctx, database)
		})
		authenticated.POST("/api/library", func(ctx *gin.Context) {
			endpoints.HandleAddMangaToLibrary(ctx, database)
		})
		authenticated.PUT("/api/library/:mangaId/progress", func(ctx *gin.Context) {
			endpoints.HandleSaveReadingProgress(ctx, database, sessionHub)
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
