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
	group.GET("/plans", handler.ListPlans)

	protected := group.Group("")
	protected.Use(identityhttp.AuthMiddleware(tokenVerifier))
	protected.GET("/me", handler.GetMySubscription)
	protected.POST("/subscribe", handler.Subscribe)
	protected.POST("/cancel", handler.Cancel)
}

func RegisterAdminRoutes(group *gin.RouterGroup, handler *AdminHandler) {
	group.POST("/plans", handler.CreatePlan)
}
