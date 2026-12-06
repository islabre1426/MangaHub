package main

import (
	"log"
	pb "mangahub/cmd/catalog/gen"
	"net"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	godotenv.Load()

	catalogServer := &MangaCatalogServer{}

	if err := catalogServer.InitCatalogDB(); err != nil {
		log.Fatal(err)
	}

	defer catalogServer.Conn.Close()

	port, ok := os.LookupEnv("GRPC_PORT")
	if !ok || port == "" {
		log.Fatal("GRPC_PORT is missing or has empty value in .env")
	}

	addr := "127.0.0.1:" + port

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	pb.RegisterMangaCatalogServer(server, catalogServer)
	log.Println("Manga catalog server listening on", addr)

	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
