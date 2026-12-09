package endpoints

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequireAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenFromHeader := ctx.GetHeader("Token")

		if tokenFromHeader == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Missing required authentication token"})
			return
		}

		claims := jwt.MapClaims{}

		token, err := jwt.ParseWithClaims(tokenFromHeader, claims, func(t *jwt.Token) (any, error) {
			secretKey, ok := os.LookupEnv("JWT_SECRET_KEY")
			if !ok || secretKey == "" {
				return []byte{}, nil
			}

			return []byte(secretKey), nil

		}, jwt.WithValidMethods([]string{JwtSigningMethod.Alg()}), jwt.WithIssuer(JwtIssuer))

		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		if !token.Valid {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Invalid requested token"})
			return
		}

		id, ok := claims["id"]
		if !ok {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Missing request user ID"})
			return
		}

		username, err := claims.GetSubject()
		if err != nil {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Missing request username"})
		}

		role, ok := claims["role"]
		if !ok {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Missing required role"})
			return
		}

		ctx.Set("id", id)
		ctx.Set("username", username)
		ctx.Set("role", role)

		ctx.Next()
	}
}
