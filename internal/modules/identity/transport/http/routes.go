package http

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	group *gin.RouterGroup,
	handler *Handler,
	tokenVerifier TokenVerifier,
) {
	group.POST("/register", handler.Register)
	group.POST("/login", handler.Login)

	protected := group.Group("")
	protected.Use(AuthMiddleware(tokenVerifier))

	protected.GET("/me", handler.Me)
	protected.PATCH("/me", handler.UpdateEmail)
	protected.PATCH("/me/passwords", handler.ChangePassword)
}

func RegisterAdminRoutes(
	group *gin.RouterGroup,
	handler *Handler,
	tokenVerifier TokenVerifier,
	userRoles UserRoleReader,
) {
	protected := group.Group("")
	protected.Use(AuthMiddleware(tokenVerifier))
	protected.Use(AdminMiddleware(userRoles))

	protected.GET("/me", handler.Me)
}
