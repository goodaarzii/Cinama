package httptransport

import (
	"github.com/gin-gonic/gin"

	cataloghttp "github.com/goodaarzii/Cinama/internal/modules/catalog/transport/http"
	healthhttp "github.com/goodaarzii/Cinama/internal/modules/health/transport/http"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	libraryhttp "github.com/goodaarzii/Cinama/internal/modules/library/transport/http"
	playbackhttp "github.com/goodaarzii/Cinama/internal/modules/playback/transport/http"
	profileshttp "github.com/goodaarzii/Cinama/internal/modules/profiles/transport/http"
	reviewshttp "github.com/goodaarzii/Cinama/internal/modules/reviews/transport/http"
	subscriptionhttp "github.com/goodaarzii/Cinama/internal/modules/subscription/transport/http"
)

type TokenVerifier interface {
	Verify(token string) (string, error)
}

func NewRouter(
	dbPinger healthhttp.DBPinger,
	identityHandler *identityhttp.Handler,
	profilesHandler *profileshttp.Handler,
	libraryHandler *libraryhttp.Handler,
	subscriptionHandler *subscriptionhttp.Handler,
	subscriptionAdminHandler *subscriptionhttp.AdminHandler,
	playbackHandler *playbackhttp.Handler,
	catalogHandler *cataloghttp.Handler,
	catalogAdminHandler *cataloghttp.AdminHandler,
	catalogImageHandler *cataloghttp.ImageHandler,
	catalogAdminImageHandler *cataloghttp.AdminImageHandler,
	reviewsHandler *reviewshttp.Handler,
	tokenVerifier TokenVerifier,
	userRoles identityhttp.UserRoleReader,
) *gin.Engine {
	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	healthHandler := healthhttp.NewHandler(dbPinger)
	healthhttp.RegisterRoutes(router.Group("/health"), healthHandler)
	registerAPIDocs(router)

	api := router.Group("/api/v1")

	api.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service": "cinama-api",
			"version": "v1",
		})
	})

	auth := api.Group("/auth")
	identityhttp.RegisterRoutes(auth, identityHandler, tokenVerifier)

	admin := api.Group("/admin")
	identityhttp.RegisterAdminRoutes(admin, identityHandler, tokenVerifier, userRoles)

	catalogAdmin := api.Group("/admin/catalog")
	catalogAdmin.Use(identityhttp.AuthMiddleware(tokenVerifier))
	catalogAdmin.Use(identityhttp.AdminMiddleware(userRoles))
	cataloghttp.RegisterAdminRoutes(catalogAdmin, catalogAdminHandler)
	cataloghttp.RegisterAdminImageRoutes(catalogAdmin, catalogAdminImageHandler)

	profiles := api.Group("/profiles")
	profileshttp.RegisterRoutes(profiles, profilesHandler, tokenVerifier)
	libraryhttp.RegisterRoutes(profiles, libraryHandler, tokenVerifier)
	reviewshttp.RegisterProfileRoutes(profiles, reviewsHandler, tokenVerifier)

	subscriptions := api.Group("/subscriptions")
	subscriptionhttp.RegisterRoutes(subscriptions, subscriptionHandler, tokenVerifier)

	subscriptionAdmin := api.Group("/admin/subscriptions")
	subscriptionAdmin.Use(identityhttp.AuthMiddleware(tokenVerifier))
	subscriptionAdmin.Use(identityhttp.AdminMiddleware(userRoles))
	subscriptionhttp.RegisterAdminRoutes(subscriptionAdmin, subscriptionAdminHandler)

	playback := api.Group("/playback")
	playback.Use(identityhttp.AuthMiddleware(tokenVerifier))
	playbackhttp.RegisterRoutes(playback, playbackHandler)

	catalog := api.Group("/catalog")
	cataloghttp.RegisterRoutes(catalog, catalogHandler)
	cataloghttp.RegisterImageRoutes(catalog, catalogImageHandler)
	reviewshttp.RegisterPublicRoutes(catalog, reviewsHandler)

	return router
}
