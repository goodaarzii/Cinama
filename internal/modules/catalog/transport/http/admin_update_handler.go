package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/transport/httpresponse"
)

type patchField[T any] struct {
	Set   bool
	Value *T
}

func (field *patchField[T]) UnmarshalJSON(data []byte) error {
	field.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		field.Value = nil
		return nil
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	field.Value = &value
	return nil
}

func (field patchField[T]) applicationField() application.PatchField[T] {
	return application.PatchField[T]{Set: field.Set, Value: field.Value}
}

type UpdateTitleRequest struct {
	Title          patchField[string]              `json:"title"`
	Description    patchField[string]              `json:"description"`
	ReleaseDate    patchField[string]              `json:"release_date"`
	RuntimeMinutes patchField[int32]               `json:"runtime_minutes"`
	MaturityRating patchField[string]              `json:"maturity_rating"`
	VideoURL       patchField[string]              `json:"video_url"`
	IsFeatured     patchField[bool]                `json:"is_featured"`
	GenreIDs       patchField[[]string]            `json:"genre_ids"`
	Cast           patchField[[]CreateCastRequest] `json:"cast"`
	Archived       patchField[bool]                `json:"archived"`
}

type UpdateGenreRequest struct {
	Name patchField[string] `json:"name"`
	Slug patchField[string] `json:"slug"`
}

type UpdatePersonRequest struct {
	Name      patchField[string] `json:"name"`
	Biography patchField[string] `json:"biography"`
}

type UpdateSeasonRequest struct {
	SeasonNumber patchField[int32]  `json:"season_number"`
	Name         patchField[string] `json:"name"`
	ReleaseDate  patchField[string] `json:"release_date"`
	Archived     patchField[bool]   `json:"archived"`
}

type UpdateEpisodeRequest struct {
	EpisodeNumber  patchField[int32]  `json:"episode_number"`
	Title          patchField[string] `json:"title"`
	Description    patchField[string] `json:"description"`
	ReleaseDate    patchField[string] `json:"release_date"`
	RuntimeMinutes patchField[int32]  `json:"runtime_minutes"`
	VideoURL       patchField[string] `json:"video_url"`
	Archived       patchField[bool]   `json:"archived"`
}

func (h *AdminHandler) UpdateTitle(c *gin.Context) {
	var request UpdateTitleRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	releaseDate, err := parsePatchDate(request.ReleaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "release_date must use YYYY-MM-DD format"})
		return
	}
	var cast application.PatchField[[]application.CreateCastInput]
	cast.Set = request.Cast.Set
	if request.Cast.Value != nil {
		members := make([]application.CreateCastInput, 0, len(*request.Cast.Value))
		for _, member := range *request.Cast.Value {
			members = append(members, application.CreateCastInput{
				PersonID:      member.PersonID,
				Role:          member.Role,
				CharacterName: member.CharacterName,
				BillingOrder:  member.BillingOrder,
			})
		}
		cast.Value = &members
	}
	title, err := h.updateTitle.Execute(c.Request.Context(), c.Param("titleID"), application.UpdateTitleInput{
		Title:          request.Title.applicationField(),
		Description:    request.Description.applicationField(),
		ReleaseDate:    releaseDate,
		RuntimeMinutes: request.RuntimeMinutes.applicationField(),
		MaturityRating: request.MaturityRating.applicationField(),
		VideoURL:       request.VideoURL.applicationField(),
		IsFeatured:     request.IsFeatured.applicationField(),
		GenreIDs:       request.GenreIDs.applicationField(),
		Cast:           cast,
		Archived:       request.Archived.applicationField(),
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, toTitleResponse(title))
}

func (h *AdminHandler) UpdateGenre(c *gin.Context) {
	var request UpdateGenreRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	genre, err := h.updateGenre.Execute(c.Request.Context(), c.Param("genreID"), application.UpdateGenreInput{
		Name: request.Name.applicationField(),
		Slug: request.Slug.applicationField(),
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, toGenreResponse(genre))
}

func (h *AdminHandler) UpdatePerson(c *gin.Context) {
	var request UpdatePersonRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	person, err := h.updatePerson.Execute(c.Request.Context(), c.Param("personID"), application.UpdatePersonInput{
		Name:      request.Name.applicationField(),
		Biography: request.Biography.applicationField(),
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, toPersonResponse(person))
}

func (h *AdminHandler) UpdateSeason(c *gin.Context) {
	var request UpdateSeasonRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	releaseDate, err := parsePatchDate(request.ReleaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "release_date must use YYYY-MM-DD format or null"})
		return
	}
	season, err := h.updateSeason.Execute(c.Request.Context(), c.Param("seasonID"), application.UpdateSeasonInput{
		SeasonNumber: request.SeasonNumber.applicationField(),
		Name:         request.Name.applicationField(),
		ReleaseDate:  releaseDate,
		Archived:     request.Archived.applicationField(),
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, toSeasonResponse(season))
}

func (h *AdminHandler) UpdateEpisode(c *gin.Context) {
	var request UpdateEpisodeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	releaseDate, err := parsePatchDate(request.ReleaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "release_date must use YYYY-MM-DD format or null"})
		return
	}
	episode, err := h.updateEpisode.Execute(c.Request.Context(), c.Param("episodeID"), application.UpdateEpisodeInput{
		EpisodeNumber:  request.EpisodeNumber.applicationField(),
		Title:          request.Title.applicationField(),
		Description:    request.Description.applicationField(),
		ReleaseDate:    releaseDate,
		RuntimeMinutes: request.RuntimeMinutes.applicationField(),
		VideoURL:       request.VideoURL.applicationField(),
		Archived:       request.Archived.applicationField(),
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, toEpisodeResponse(episode))
}

func (h *AdminHandler) DeleteTitle(c *gin.Context) {
	deleteCatalogResource(c, h.deleteTitle, c.Param("titleID"), "Title archived successfully.")
}

func (h *AdminHandler) DeleteGenre(c *gin.Context) {
	deleteCatalogResource(c, h.deleteGenre, c.Param("genreID"), "Genre deleted successfully.")
}

func (h *AdminHandler) DeletePerson(c *gin.Context) {
	deleteCatalogResource(c, h.deletePerson, c.Param("personID"), "Person deleted successfully.")
}

func (h *AdminHandler) DeleteSeason(c *gin.Context) {
	deleteCatalogResource(c, h.deleteSeason, c.Param("seasonID"), "Season archived successfully.")
}

func (h *AdminHandler) DeleteEpisode(c *gin.Context) {
	deleteCatalogResource(c, h.deleteEpisode, c.Param("episodeID"), "Episode archived successfully.")
}

func deleteCatalogResource(c *gin.Context, useCase DeleteResourceUseCase, id, message string) {
	if err := useCase.Execute(c.Request.Context(), id); err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpresponse.SuccessResponse{Success: true, Message: message})
}

func parsePatchDate(field patchField[string]) (application.PatchField[time.Time], error) {
	result := application.PatchField[time.Time]{Set: field.Set}
	if !field.Set || field.Value == nil {
		return result, nil
	}
	value, err := parseCatalogDate(*field.Value)
	if err != nil {
		return application.PatchField[time.Time]{}, err
	}
	result.Value = &value
	return result, nil
}
