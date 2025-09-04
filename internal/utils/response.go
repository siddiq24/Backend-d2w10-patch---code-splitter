package utils

import "github.com/gin-gonic/gin"

func JSONResponse(ctx *gin.Context, status int, success bool, message string, data interface{}) {
	ctx.JSON(status, gin.H{
		"success": success,
		"message": message,
		"data":    data,
	})
}
