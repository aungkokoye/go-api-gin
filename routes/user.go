package routes

import (
	"net/http"

	"github.com/aungkokoye/go_restapi/models"
	"github.com/aungkokoye/go_restapi/utils"
	"github.com/gin-gonic/gin"
)

func register(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not parse request data"})
		return
	}

	err = user.Save()

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "Could not save user"})
		return
	}

	user.Password = "***"

	context.JSON(http.StatusCreated, user)
}

func getUsers(context *gin.Context) {
	users, err := models.GetAllUsers()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "Could not fetch users"})
		return
	}

	context.JSON(http.StatusOK, users)
}

func login(context *gin.Context) {
    var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not parse request data"})
		return
	}

	err = user.CheckPassword()
	
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"error" : "invalid credentials"})
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Email)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "cannot generate JWT token"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message" : "login successful", "JWT" : token})
}