package middlewares

import (
	"net/http"

	"github.com/aungkokoye/go_restapi/utils"
	"github.com/gin-gonic/gin"
)


func Authorization(context *gin.Context) {
	token := context.Request.Header.Get("Authorization")
	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error" : "authorization token missing"})
		return
	}

	userID, err :=  utils.ValidateToken(token)
	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error" : "invalid JWT token"})
		return
	}

	context.Set("UserID", userID)
	context.Next()
}