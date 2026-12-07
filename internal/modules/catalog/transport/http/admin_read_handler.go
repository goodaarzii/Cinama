package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type AdminTitleResponse struct {
	TitleResponse
	VideoURL *string `json:"video_url,omitempty"`
}

type AdminTitlesResponse struct {
	Titles     []AdminTitleResponse     `json:"titles"`
	Pagination application.PageMetadata `json:"pagination"`
}

type AdminEpisodeResponse struct {
	EpisodeResponse
	VideoURL *string `json:"video_url,omitempty"`
}

type AdminEpisodesResponse struct {
	Episodes []AdminEpisodeResponse `json:"episodes"`
}

func (h *AdminHandler) ListTitles(c *gin.Context) {
	page, ok := parsePage(c)
	if !ok {
		return
	}
	includeArchived, ok := parseIncludeArchived(c)
	if !ok {
		return
	}
	filter := application.TitleFilter{
		Search:    queryValue(c, "q"),
		SortBy:    "title",
		SortOrder: "asc",
	}
	if contentType := queryValue(c, "type"); contentType != nil {
		value := domain.ContentType(*contentType)
		filter.Type = &value
	}
	titles, pagination, err := h.listTitles.Execute(c.Request.Context(), filter, page, includeArchived)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	response := AdminTitlesResponse{Titles: make([]AdminTitleResponse, 0, len(titles)), Pagination: pagination}
	for _, title := range titles {
		response.Titles = append(response.Titles, toAdminTitleResponse(title))
	}
	c.JSON(http.StatusOK, response)
}

func (h *AdminHandler) GetTitle(c *gin.Context) {
	title, err := h.getTitle.Execute(c.Request.Context(), c.Param("titleID"))
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, toAdminTitleResponse(title))
}

func (h *AdminHandler) ListSeasons(c *gin.Context) {
	includeArchived, ok := parseIncludeArchived(c)
	if !ok {
		return
	}
	seasons, err := h.listSeasons.Execute(c.Request.Context(), c.Param("titleID"), includeArchived)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	response := ListSeasonsResponse{Seasons: make([]SeasonResponse, 0, len(seasons))}
	for _, season := range seasons {
		response.Seasons = append(response.Seasons, toSeasonResponse(season))
	}
	c.JSON(http.StatusOK, response)
}

func (h *AdminHandler) ListEpisodes(c *gin.Context) {
	includeArchived, ok := parseIncludeArchived(c)
	if !ok {
		return
	}
	episodes, err := h.listEpisodes.Execute(c.Request.Context(), c.Param("seasonID"), includeArchived)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	response := AdminEpisodesResponse{Episodes: make([]AdminEpisodeResponse, 0, len(episodes))}
	for _, episode := range episodes {
		response.Episodes = append(response.Episodes, AdminEpisodeResponse{
			EpisodeResponse: toEpisodeResponse(episode),
			VideoURL:        episode.VideoURL,
		})
	}
	c.JSON(http.StatusOK, response)
}

func parseIncludeArchived(c *gin.Context) (bool, bool) {
	value, exists := c.GetQuery("include_archived")
	if !exists || value == "" {
		return false, true
	}
	includeArchived, err := strconv.ParseBool(value)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "include_archived must be true or false"})
		return false, false
	}
	return includeArchived, true
}

func toAdminTitleResponse(title domain.Title) AdminTitleResponse {
	return AdminTitleResponse{TitleResponse: toTitleResponse(title), VideoURL: title.VideoURL}
}
