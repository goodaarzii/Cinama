package http

import (
	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
)

func RegisterPublicRoutes(group *gin.RouterGroup, handler *Handler) {
	group.GET("/titles/:titleID/reviews", handler.ListReviews)
}

func RegisterProfileRoutes(group *gin.RouterGroup, handler *Handler, tokenVerifier identityhttp.TokenVerifier) {
	protected := group.Group("")
	protected.Use(identityhttp.AuthMiddleware(tokenVerifier))
	protected.GET("/:profileID/reviews/:titleID", handler.GetOwnReview)
	protected.POST("/:profileID/reviews/:titleID", handler.CreateReview)
	protected.PATCH("/:profileID/reviews/:titleID", handler.UpdateReview)
	protected.DELETE("/:profileID/reviews/:titleID", handler.DeleteReview)
}
