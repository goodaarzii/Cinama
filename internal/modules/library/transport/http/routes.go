package http

import (
	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
)

func RegisterRoutes(group *gin.RouterGroup, handler *Handler, tokenVerifier identityhttp.TokenVerifier) {
	protected := group.Group("")
	protected.Use(identityhttp.AuthMiddleware(tokenVerifier))

	protected.GET("/:profileID/favorites", handler.ListFavorites)
	protected.POST("/:profileID/favorites", handler.AddFavorite)
	protected.DELETE("/:profileID/favorites/:titleID", handler.RemoveFavorite)
	protected.GET("/:profileID/watchlist", handler.ListWatchlist)
	protected.POST("/:profileID/watchlist", handler.AddToWatchlist)
	protected.DELETE("/:profileID/watchlist/:titleID", handler.RemoveFromWatchlist)
}
