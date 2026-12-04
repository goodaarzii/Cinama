package http

import "github.com/gin-gonic/gin"

func RegisterRoutes(group *gin.RouterGroup, handler *Handler) {
	group.GET("/titles", handler.ListTitles)
	group.GET("/titles/:titleID", handler.GetTitle)
	group.GET("/titles/:titleID/seasons", handler.ListSeasons)
	group.GET("/seasons/:seasonID/episodes", handler.ListEpisodes)
	group.GET("/genres", handler.ListGenres)
	group.GET("/people", handler.ListPeople)
	group.GET("/people/:personID", handler.GetPerson)
}
