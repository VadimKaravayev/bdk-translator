package main

import (
	"bdk-translator/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	handlers.RegisterRoutes(router)

	router.Run(":8080")
}
