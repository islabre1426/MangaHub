package endpoints

import (
	"database/sql"
	"mangahub/cmd/backend/db"
	"net/http"
	"os"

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

func HandleLogin(ctx *gin.Context, db *db.BackendDB) {
	var input loginInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Please specify all required fields"})
		return
	}

	user, err := db.GetUser(input.Username)

	if err == sql.ErrNoRows {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Invalid password for " + input.Username})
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

	ctx.JSON(http.StatusOK, gin.H{"token": signed})
}

func HandleRegister(ctx *gin.Context, db *db.BackendDB) {
	var input registerInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Please specify all required fields"})
		return
	}

	if input.Password != input.RepeatPassword {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Password did not match"})
		return
	}

	if err := db.AddUser(input.Username, input.Password); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{})
}
