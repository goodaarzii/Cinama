package http

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type CreateTitleUseCase interface {
	Execute(context.Context, application.CreateTitleInput) (domain.Title, error)
}

type CreateGenreUseCase interface {
	Execute(context.Context, application.CreateGenreInput) (domain.Genre, error)
}

type CreatePersonUseCase interface {
	Execute(context.Context, application.CreatePersonInput) (domain.Person, error)
}

type CreateSeasonUseCase interface {
	Execute(context.Context, string, application.CreateSeasonInput) (domain.Season, error)
}

type CreateEpisodeUseCase interface {
	Execute(context.Context, string, application.CreateEpisodeInput) (domain.Episode, error)
}

type AdminHandler struct {
	createTitle   CreateTitleUseCase
	createGenre   CreateGenreUseCase
	createPerson  CreatePersonUseCase
	createSeason  CreateSeasonUseCase
	createEpisode CreateEpisodeUseCase
}

func NewAdminHandler(
	createTitle CreateTitleUseCase,
	createGenre CreateGenreUseCase,
	createPerson CreatePersonUseCase,
	createSeason CreateSeasonUseCase,
	createEpisode CreateEpisodeUseCase,
) *AdminHandler {
	return &AdminHandler{
		createTitle:   createTitle,
		createGenre:   createGenre,
		createPerson:  createPerson,
		createSeason:  createSeason,
		createEpisode: createEpisode,
	}
}

type CreateTitleRequest struct {
	Type           domain.ContentType  `json:"type"`
	Title          string              `json:"title"`
	Description    string              `json:"description"`
	ReleaseDate    string              `json:"release_date"`
	RuntimeMinutes *int32              `json:"runtime_minutes"`
	MaturityRating *string             `json:"maturity_rating"`
	PosterURL      *string             `json:"poster_url"`
	BackdropURL    *string             `json:"backdrop_url"`
	GenreIDs       []string            `json:"genre_ids"`
	Cast           []CreateCastRequest `json:"cast"`
}

type CreateCastRequest struct {
	PersonID      string  `json:"person_id"`
	Role          string  `json:"role"`
	CharacterName *string `json:"character_name"`
	BillingOrder  int32   `json:"billing_order"`
}

type CreateGenreRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CreatePersonRequest struct {
	Name            string  `json:"name"`
	Biography       string  `json:"biography"`
	ProfileImageURL *string `json:"profile_image_url"`
}

type CreateSeasonRequest struct {
	SeasonNumber int32   `json:"season_number"`
	Name         string  `json:"name"`
	ReleaseDate  *string `json:"release_date"`
}

type CreateEpisodeRequest struct {
	EpisodeNumber  int32   `json:"episode_number"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	ReleaseDate    *string `json:"release_date"`
	RuntimeMinutes *int32  `json:"runtime_minutes"`
}

func (h *AdminHandler) CreateTitle(c *gin.Context) {
	var request CreateTitleRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	releaseDate, err := parseCatalogDate(request.ReleaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "release_date must use YYYY-MM-DD format"})
		return
	}
	cast := make([]application.CreateCastInput, 0, len(request.Cast))
	for _, member := range request.Cast {
		cast = append(cast, application.CreateCastInput{
			PersonID:      member.PersonID,
			Role:          member.Role,
			CharacterName: member.CharacterName,
			BillingOrder:  member.BillingOrder,
		})
	}
	title, err := h.createTitle.Execute(c.Request.Context(), application.CreateTitleInput{
		Type:           request.Type,
		Title:          request.Title,
		Description:    request.Description,
		ReleaseDate:    releaseDate,
		RuntimeMinutes: request.RuntimeMinutes,
		MaturityRating: request.MaturityRating,
		PosterURL:      request.PosterURL,
		BackdropURL:    request.BackdropURL,
		GenreIDs:       request.GenreIDs,
		Cast:           cast,
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toTitleResponse(title))
}

func (h *AdminHandler) CreateGenre(c *gin.Context) {
	var request CreateGenreRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	genre, err := h.createGenre.Execute(c.Request.Context(), application.CreateGenreInput{
		Name: request.Name,
		Slug: request.Slug,
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toGenreResponse(genre))
}

func (h *AdminHandler) CreatePerson(c *gin.Context) {
	var request CreatePersonRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	person, err := h.createPerson.Execute(c.Request.Context(), application.CreatePersonInput{
		Name:            request.Name,
		Biography:       request.Biography,
		ProfileImageURL: request.ProfileImageURL,
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toPersonResponse(person))
}

func (h *AdminHandler) CreateSeason(c *gin.Context) {
	var request CreateSeasonRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	releaseDate, err := parseOptionalCatalogDate(request.ReleaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "release_date must use YYYY-MM-DD format"})
		return
	}
	season, err := h.createSeason.Execute(c.Request.Context(), c.Param("titleID"), application.CreateSeasonInput{
		SeasonNumber: request.SeasonNumber,
		Name:         request.Name,
		ReleaseDate:  releaseDate,
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toSeasonResponse(season))
}

func (h *AdminHandler) CreateEpisode(c *gin.Context) {
	var request CreateEpisodeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	releaseDate, err := parseOptionalCatalogDate(request.ReleaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "release_date must use YYYY-MM-DD format"})
		return
	}
	episode, err := h.createEpisode.Execute(c.Request.Context(), c.Param("seasonID"), application.CreateEpisodeInput{
		EpisodeNumber:  request.EpisodeNumber,
		Title:          request.Title,
		Description:    request.Description,
		ReleaseDate:    releaseDate,
		RuntimeMinutes: request.RuntimeMinutes,
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toEpisodeResponse(episode))
}

func parseCatalogDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", strings.TrimSpace(value))
}

func parseOptionalCatalogDate(value *string) (*time.Time, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	date, err := parseCatalogDate(*value)
	if err != nil {
		return nil, err
	}
	return &date, nil
}
