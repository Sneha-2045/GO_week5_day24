package main

import (
	"blog-api/config"
	"blog-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()

	router := gin.Default()

	routes.SetupRoutes(router)

	router.Run(":8080")
}