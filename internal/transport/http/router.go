package httptransport

import (
	"github.com/gin-gonic/gin"

	healthhttp "github.com/goodaarzii/Cinama/internal/modules/health/transport/http"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	profileshttp "github.com/goodaarzii/Cinama/internal/modules/profiles/transport/http"
)

type TokenVerifier interface {
	Verify(token string) (string, error)
}

func NewRouter(
	dbPinger healthhttp.DBPinger,
	identityHandler *identityhttp.Handler,
	profilesHandler *profileshttp.Handler,
	tokenVerifier TokenVerifier,
) *gin.Engine {
	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	healthHandler := healthhttp.NewHandler(dbPinger)
	healthhttp.RegisterRoutes(router.Group("/health"), healthHandler)

	api := router.Group("/api/v1")

	api.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service": "cinama-api",
			"version": "v1",
		})
	})

	auth := api.Group("/auth")
	identityhttp.RegisterRoutes(auth, identityHandler, tokenVerifier)

	profiles := api.Group("/profiles")
	profileshttp.RegisterRoutes(profiles, profilesHandler, tokenVerifier)

	return router
}
