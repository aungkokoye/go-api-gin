package main

import (
	"github.com/aungkokoye/go_restapi/routes"
	"github.com/aungkokoye/go_restapi/db"
	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	db.InitDB()
	routes.RegisterRoutes(server)

	server.Run(":8080")
}

