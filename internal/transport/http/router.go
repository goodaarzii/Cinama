package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"

	healthhttp "github.com/goodaarzii/Cinama/internal/modules/health/transport/http"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
)

func NewRouter(
	dbPinger healthhttp.DBPinger,
	identityHandler *identityhttp.Handler,
) *gin.Engine {

	router := gin.New()

	router.Use(
		gin.Logger(),
		gin.Recovery(),
	)

	// Health module
	healthGroup := router.Group("/health")

	healthHandler := healthhttp.NewHandler(dbPinger)

	healthhttp.RegisterRoutes(
		healthGroup,
		healthHandler,
	)

	// API v1
	api := router.Group("/api/v1")

	api.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "cinama-api",
			"version": "v1",
		})
	})

	// Identity module
	identityhttp.RegisterRoutes(
		api.Group("/auth"),
		identityHandler,
	)

	return router
}
