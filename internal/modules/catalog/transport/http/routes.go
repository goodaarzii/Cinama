package http

import "github.com/gin-gonic/gin"

func RegisterRoutes(group *gin.RouterGroup, handler *Handler) {
	group.GET("/featured", handler.ListFeaturedTitles)
	group.GET("/titles", handler.ListTitles)
	group.GET("/titles/:titleID", handler.GetTitle)
	group.GET("/titles/:titleID/seasons", handler.ListSeasons)
	group.GET("/seasons/:seasonID/episodes", handler.ListEpisodes)
	group.GET("/genres", handler.ListGenres)
	group.GET("/people", handler.ListPeople)
	group.GET("/people/:personID", handler.GetPerson)
}

func RegisterImageRoutes(group *gin.RouterGroup, handler *ImageHandler) {
	group.GET("/:ownerType/:ownerID/images", handler.ListImages)
}

func RegisterAdminRoutes(group *gin.RouterGroup, handler *AdminHandler) {
	group.GET("/titles", handler.ListTitles)
	group.GET("/titles/:titleID", handler.GetTitle)
	group.GET("/titles/:titleID/seasons", handler.ListSeasons)
	group.GET("/seasons/:seasonID/episodes", handler.ListEpisodes)
	group.POST("/titles", handler.CreateTitle)
	group.POST("/genres", handler.CreateGenre)
	group.POST("/people", handler.CreatePerson)
	group.POST("/titles/:titleID/seasons", handler.CreateSeason)
	group.POST("/seasons/:seasonID/episodes", handler.CreateEpisode)
	group.PATCH("/titles/:titleID", handler.UpdateTitle)
	group.DELETE("/titles/:titleID", handler.DeleteTitle)
	group.PATCH("/genres/:genreID", handler.UpdateGenre)
	group.DELETE("/genres/:genreID", handler.DeleteGenre)
	group.PATCH("/people/:personID", handler.UpdatePerson)
	group.DELETE("/people/:personID", handler.DeletePerson)
	group.PATCH("/seasons/:seasonID", handler.UpdateSeason)
	group.DELETE("/seasons/:seasonID", handler.DeleteSeason)
	group.PATCH("/episodes/:episodeID", handler.UpdateEpisode)
	group.DELETE("/episodes/:episodeID", handler.DeleteEpisode)
}

func RegisterAdminImageRoutes(group *gin.RouterGroup, handler *AdminImageHandler) {
	group.POST("/:ownerType/:ownerID/images", handler.CreateImage)
	group.PATCH("/images/:imageID", handler.UpdateImage)
	group.DELETE("/images/:imageID", handler.DeleteImage)
}
