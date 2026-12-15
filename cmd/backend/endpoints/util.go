package endpoints

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func GetIdFromGinContext(ctx *gin.Context) (*int64, error) {
	rawID, ok := ctx.Get("id")
	if !ok {
		return nil, fmt.Errorf("missing required user ID")
	}

	switch v := rawID.(type) {
	case int64:
		return &v, nil
	case float64:
		id := int64(v)
		return &id, nil
	case int:
		id := int64(v)
		return &id, nil
	default:
		return nil, fmt.Errorf("ID is not a number")
	}
}

func GetUsernameFromGinContext(ctx *gin.Context) (*string, error) {
	rawUsername, ok := ctx.Get("username")
	if !ok {
		return nil, fmt.Errorf("missing required username")
	}

	username, ok := rawUsername.(string)
	if !ok {
		return nil, fmt.Errorf("username is not a string")
	}

	return &username, nil
}

func GetRoleFromGinContext(ctx *gin.Context) (*string, error) {
	rawRole, ok := ctx.Get("role")
	if !ok {
		return nil, fmt.Errorf("missing required role")
	}

	role, ok := rawRole.(string)
	if !ok {
		return nil, fmt.Errorf("role is not a string")
	}

	return &role, nil
}
