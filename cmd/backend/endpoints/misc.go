package endpoints

import (
	"mangahub/cmd/backend/catalog"
	pb "mangahub/cmd/catalog/gen"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

const healthCheckTimeout = 500 * time.Millisecond

func resolveHostPort(envKey, defaultPort string) string {
	port, ok := os.LookupEnv(envKey)
	if !ok || port == "" {
		port = defaultPort
	}
	return "127.0.0.1:" + port
}

func checkTCPHealth(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, healthCheckTimeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func checkUDPHealth(addr string, udpConn *net.UDPConn) bool {
	if udpConn != nil && udpConn.LocalAddr() == nil {
		return false
	}
	conn, err := net.DialTimeout("udp", addr, healthCheckTimeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func HandleHealthCheck(ctx *gin.Context, client pb.MangaCatalogClient, udpConn *net.UDPConn) {
	tcpAddr := resolveHostPort("TCP_PORT", "9090")
	udpAddr := resolveHostPort("UDP_PORT", "9091")

	_, catalogErr := catalog.CallPing(client)
	catalogOK := catalogErr == nil
	tcpOK := checkTCPHealth(tcpAddr)
	udpOK := checkUDPHealth(udpAddr, udpConn)

	allHealthy := catalogOK && tcpOK && udpOK
	statusCode := http.StatusOK
	if !allHealthy {
		statusCode = http.StatusServiceUnavailable
	}

	payload := gin.H{
		"backend": true,
		"catalog": catalogOK,
		"tcp":     tcpOK,
		"udp":     udpOK,
	}

	if !catalogOK {
		payload["error"] = "Catalog not available"
	}

	ctx.JSON(statusCode, payload)
}
