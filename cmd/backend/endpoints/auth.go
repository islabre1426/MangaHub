package endpoints

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequireAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenFromHeader := ctx.GetHeader("Token")

		if tokenFromHeader == "" {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Missing required authentication token"})
			return
		}

		claims := jwt.MapClaims{}

		_, err := jwt.ParseWithClaims(tokenFromHeader, claims, func(t *jwt.Token) (any, error) {
			if t.Method != JwtSigningMethod {
				return nil, fmt.Errorf("Wrong signing method used by the system")
			}

			secretKey, ok := os.LookupEnv("JWT_SECRET_KEY")
			if !ok || secretKey == "" {
				return nil, fmt.Errorf("Cannot load JWT secret key from .env")
			}

			return secretKey, nil
		})

		if err != nil {
			ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		}
	}
}
