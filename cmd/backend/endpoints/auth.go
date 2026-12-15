package endpoints

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func extractToken(ctx *gin.Context) string {
	authHeader := ctx.GetHeader("Authorization")
	if authHeader != "" {
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			return strings.TrimSpace(authHeader[7:])
		}
		return strings.TrimSpace(authHeader)
	}
	return strings.TrimSpace(ctx.GetHeader("Token"))
}

func RequireAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		rawToken := extractToken(ctx)
		if rawToken == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Missing required authentication token"})
			ctx.Abort()
			return
		}

		secretKey, ok := os.LookupEnv("JWT_SECRET_KEY")
		if !ok || secretKey == "" {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Missing required JWT secret key"})
			ctx.Abort()
			return
		}

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(rawToken, claims, func(t *jwt.Token) (any, error) {
			return []byte(secretKey), nil
		}, jwt.WithValidMethods([]string{JwtSigningMethod.Alg()}), jwt.WithIssuer(JwtIssuer))

		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			ctx.Abort()
			return
		}

		if !token.Valid {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Invalid requested token"})
			ctx.Abort()
			return
		}

		id, ok := claims["id"]
		if !ok {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Missing request user ID"})
			ctx.Abort()
			return
		}

		username, err := claims.GetSubject()
		if err != nil || username == "" {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Missing request username"})
			ctx.Abort()
			return
		}

		role, ok := claims["role"]
		if !ok {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Missing required role"})
			ctx.Abort()
			return
		}

		ctx.Set("id", id)
		ctx.Set("username", username)
		ctx.Set("role", role)

		ctx.Next()
	}
}
