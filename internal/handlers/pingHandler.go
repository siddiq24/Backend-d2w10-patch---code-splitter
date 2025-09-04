package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PingHandler struct{}

func NewPingHandler() *PingHandler {
	return &PingHandler{}
}

func (p *PingHandler) GetPing(ctx *gin.Context) {
	reqId := ctx.GetHeader("X-request-ID")
	contType := ctx.GetHeader("Content-Type")
	ctx.JSON(http.StatusOK, gin.H{
		"msg":         "ok",
		"requestID":   reqId,
		"contentType": contType,
	})
}
