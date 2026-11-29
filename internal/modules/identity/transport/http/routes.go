package identityhttp

import "github.com/gin-gonic/gin"

func RegisterRoutes(
	group *gin.RouterGroup,
	handler *Handler,
) {
	group.POST("/register", handler.Register)
}
