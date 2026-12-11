package udp

import (
	"log"
	"net"
	"os"
)

var bufferSize = 1024

func StartUdpServer(subscriberHub *SubscriberHub) {
	udpPort, ok := os.LookupEnv("UDP_PORT")
	if !ok || udpPort == "" {
		log.Fatal("UDP_PORT is missing or has empty value in .env")
	}

	addr := "127.0.0.1:" + udpPort

	resolvedAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		log.Fatalf("Failed to resolve UDP address for %s: %v", addr, err)
	}

	conn, err := net.ListenUDP("udp", resolvedAddr)
	if err != nil {
		log.Fatal("Failed to start UDP server: ", err)
	}

	defer conn.Close()

	log.Println("MangaHub UDP server listening on", addr)

	buffer := make([]byte, bufferSize)

	for {
		_, client, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Println("Failed to read UDP incoming message:", err)
			continue
		}

		subscriberHub.register <- client
	}
}
