package healthhttp

import "github.com/gin-gonic/gin"

func RegisterRoutes(
	group *gin.RouterGroup,
	handler *Handler,
) {
	group.GET("/live", handler.Live)
	group.GET("/ready", handler.Ready)
}
