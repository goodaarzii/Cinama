package http

import "github.com/gin-gonic/gin"

func RegisterRoutes(group *gin.RouterGroup, handler *Handler) {
	group.POST("/sessions", handler.StartSession)
	group.DELETE("/sessions/:sessionID", handler.StopSession)
}
