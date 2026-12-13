package endpoints

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func GetIdFromGinContext(ctx *gin.Context) (*int64, error) {
	rawId, ok := ctx.Get("id")
	if !ok {
		return nil, fmt.Errorf("Missing required user ID")
	}

	retrievedId, ok := rawId.(float64)
	if !ok {
		return nil, fmt.Errorf("ID is not a number")
	}

	id := int64(retrievedId)

	return &id, nil
}

func GetUsernameFromGinContext(ctx *gin.Context) (*string, error) {
	rawUsername, ok := ctx.Get("username")
	if !ok {
		return nil, fmt.Errorf("Missing required username")
	}

	username, ok := rawUsername.(string)
	if !ok {
		return nil, fmt.Errorf("Username is not a string")
	}

	return &username, nil
}

func GetRoleFromGinContext(ctx *gin.Context) (*string, error) {
	rawRole, ok := ctx.Get("role")
	if !ok {
		return nil, fmt.Errorf("Missing required role")
	}

	role, ok := rawRole.(string)
	if !ok {
		return nil, fmt.Errorf("Role is not a string")
	}

	return &role, nil
}
