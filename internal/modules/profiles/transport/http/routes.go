package http

import (
	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
)

func RegisterRoutes(
	group *gin.RouterGroup,
	handler *Handler,
	tokenVerifier identityhttp.TokenVerifier,
) {
	protected := group.Group("")
	protected.Use(identityhttp.AuthMiddleware(tokenVerifier))

	protected.GET("", handler.List)
	protected.POST("", handler.Create)
	protected.GET("/:profileID", handler.Get)
	protected.POST("/:profileID/select", handler.Select)
	protected.PATCH("/:profileID", handler.Update)
	protected.DELETE("/:profileID", handler.Delete)
}
