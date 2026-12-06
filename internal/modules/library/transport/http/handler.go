package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	"github.com/goodaarzii/Cinama/internal/modules/library/domain"
	"github.com/goodaarzii/Cinama/internal/transport/httpresponse"
)

type ListCollectionUseCase interface {
	Execute(context.Context, string, string, domain.Collection) ([]domain.SavedTitle, error)
}

type AddToCollectionUseCase interface {
	Execute(context.Context, string, string, string, domain.Collection) (bool, error)
}

type RemoveFromCollectionUseCase interface {
	Execute(context.Context, string, string, string, domain.Collection) error
}

type Handler struct {
	list   ListCollectionUseCase
	add    AddToCollectionUseCase
	remove RemoveFromCollectionUseCase
}

func NewHandler(
	list ListCollectionUseCase,
	add AddToCollectionUseCase,
	remove RemoveFromCollectionUseCase,
) *Handler {
	return &Handler{list: list, add: add, remove: remove}
}

type AddTitleRequest struct {
	TitleID string `json:"title_id" binding:"required"`
}

type SavedTitleResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Type      string    `json:"type"`
	PosterURL *string   `json:"poster_url,omitempty"`
	SavedAt   time.Time `json:"saved_at"`
}

type ListTitlesResponse struct {
	Titles []SavedTitleResponse `json:"titles"`
}

type AddTitleResponse struct {
	TitleID string `json:"title_id"`
	Added   bool   `json:"added"`
}

func (h *Handler) ListFavorites(c *gin.Context) {
	h.listCollection(c, domain.CollectionFavorites)
}

func (h *Handler) AddFavorite(c *gin.Context) {
	h.addToCollection(c, domain.CollectionFavorites)
}

func (h *Handler) RemoveFavorite(c *gin.Context) {
	h.removeFromCollection(c, domain.CollectionFavorites)
}

func (h *Handler) ListWatchlist(c *gin.Context) {
	h.listCollection(c, domain.CollectionWatchlist)
}

func (h *Handler) AddToWatchlist(c *gin.Context) {
	h.addToCollection(c, domain.CollectionWatchlist)
}

func (h *Handler) RemoveFromWatchlist(c *gin.Context) {
	h.removeFromCollection(c, domain.CollectionWatchlist)
}

func (h *Handler) listCollection(c *gin.Context, collection domain.Collection) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		writeError(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	titles, err := h.list.Execute(c.Request.Context(), userID, c.Param("profileID"), collection)
	if err != nil {
		writeDomainError(c, err)
		return
	}
	response := ListTitlesResponse{Titles: make([]SavedTitleResponse, 0, len(titles))}
	for _, title := range titles {
		response.Titles = append(response.Titles, toSavedTitleResponse(title))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) addToCollection(c *gin.Context, collection domain.Collection) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		writeError(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	var request AddTitleRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request body")
		return
	}
	added, err := h.add.Execute(c.Request.Context(), userID, c.Param("profileID"), request.TitleID, collection)
	if err != nil {
		writeDomainError(c, err)
		return
	}
	status := http.StatusOK
	if added {
		status = http.StatusCreated
	}
	c.JSON(status, AddTitleResponse{TitleID: request.TitleID, Added: added})
}

func (h *Handler) removeFromCollection(c *gin.Context, collection domain.Collection) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		writeError(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := h.remove.Execute(
		c.Request.Context(),
		userID,
		c.Param("profileID"),
		c.Param("titleID"),
		collection,
	); err != nil {
		writeDomainError(c, err)
		return
	}
	message := "Favorite removed successfully."
	if collection == domain.CollectionWatchlist {
		message = "Watchlist item removed successfully."
	}
	c.JSON(http.StatusOK, httpresponse.SuccessResponse{Success: true, Message: message})
}

func toSavedTitleResponse(title domain.SavedTitle) SavedTitleResponse {
	return SavedTitleResponse{
		ID: title.ID, Title: title.Title, Type: title.Type, PosterURL: title.PosterURL, SavedAt: title.SavedAt,
	}
}

func writeDomainError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(c, http.StatusBadRequest, "invalid collection input")
	case errors.Is(err, domain.ErrProfileNotFound):
		writeError(c, http.StatusNotFound, "profile not found")
	case errors.Is(err, domain.ErrTitleNotFound):
		writeError(c, http.StatusNotFound, "active catalog title not found")
	default:
		writeError(c, http.StatusInternalServerError, "internal server error")
	}
}

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
