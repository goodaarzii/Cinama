package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"

	healthhttp "github.com/yourname/cineflow/internal/modules/health/transport/http"
)

func NewRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Liveness only: this confirms the process is running.
	healthGroup := router.Group("/health")
	healthhttp.RegisterRoutes(healthGroup)

	api := router.Group("/api/v1")
	api.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "cineflow-api",
			"version": "v1",
		})
	})

	// Add module route registration here as modules are implemented:
	// identityhttp.RegisterRoutes(api.Group("/auth"), identityHandler)
	// cataloghttp.RegisterRoutes(api.Group("/catalog"), catalogHandler)

	return router
}
