package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func handleHealth(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
