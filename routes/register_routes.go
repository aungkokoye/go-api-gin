package routes

import (
	"github.com/aungkokoye/go_restapi/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	authorizeGroup := server.Group("/")
	authorizeGroup.Use(middlewares.Authorization)

	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)

	authorizeGroup.POST("/events", createEvent)	// server.POST("/events", middlewares.Authorization, createEvent)
	authorizeGroup.PUT("/events/:id", updateEvent)
	authorizeGroup.DELETE("/events/:id", deleteEvent)

	authorizeGroup.POST("/events/:id/register", registerEvent)
	authorizeGroup.DELETE("/events/:id/register", cancelEvent)

	server.GET("/users", getUsers)
	server.POST("/users", register)
	server.POST("/login", login)
}