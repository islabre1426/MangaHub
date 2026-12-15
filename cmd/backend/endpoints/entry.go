package endpoints

import (
	"database/sql"
	"errors"
	"mangahub/cmd/backend/db"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type loginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type registerInput struct {
	Username       string `json:"username" binding:"required"`
	Password       string `json:"password" binding:"required"`
	RepeatPassword string `json:"repeatPassword" binding:"required"`
}

var (
	JwtSigningMethod = jwt.SigningMethodHS256
	JwtIssuer        = "MangaHub"
)

func HandleLogin(ctx *gin.Context, database *db.BackendDB) {
	var input loginInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Please specify all required fields"})
		return
	}

	user, err := database.GetUser(input.Username)
	if errors.Is(err, sql.ErrNoRows) {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password for " + input.Username})
		return
	}

	secretKey, ok := os.LookupEnv("JWT_SECRET_KEY")
	if !ok || secretKey == "" {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Missing required JWT secret key"})
		return
	}

	token := jwt.NewWithClaims(JwtSigningMethod, jwt.MapClaims{
		"iss":  JwtIssuer,
		"sub":  input.Username,
		"id":   user.ID,
		"role": user.Role,
	})

	signed, err := token.SignedString([]byte(secretKey))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sign JWT token with secret key: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"token":   signed,
		"user_id": user.ID,
	})
}

func HandleRegister(ctx *gin.Context, database *db.BackendDB) {
	var input registerInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Please specify all required fields"})
		return
	}

	if input.Password != input.RepeatPassword {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Password did not match"})
		return
	}

	if err := database.AddUser(input.Username, input.Password); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") || strings.Contains(strings.ToLower(err.Error()), "exists") {
			ctx.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{})
}
