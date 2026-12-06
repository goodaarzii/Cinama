package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	"github.com/goodaarzii/Cinama/internal/modules/playback/domain"
	"github.com/goodaarzii/Cinama/internal/transport/httpresponse"
)

type StartSessionUseCase interface {
	Execute(context.Context, string, string, domain.ContentType, string) (domain.Session, error)
}

type StopSessionUseCase interface {
	Execute(context.Context, string, string) error
}

type Handler struct {
	startSession StartSessionUseCase
	stopSession  StopSessionUseCase
}

func NewHandler(startSession StartSessionUseCase, stopSession StopSessionUseCase) *Handler {
	return &Handler{startSession: startSession, stopSession: stopSession}
}

type StartSessionRequest struct {
	ProfileID   string `json:"profile_id"`
	ContentType string `json:"content_type"`
	ContentID   string `json:"content_id"`
}

type SessionResponse struct {
	ID          string    `json:"id"`
	ProfileID   string    `json:"profile_id"`
	ContentType string    `json:"content_type"`
	ContentID   string    `json:"content_id"`
	StreamURL   string    `json:"stream_url"`
	StartedAt   time.Time `json:"started_at"`
}

func (h *Handler) StartSession(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var request StartSessionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	session, err := h.startSession.Execute(c.Request.Context(), userID, request.ProfileID, domain.ContentType(request.ContentType), request.ContentID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, SessionResponse{
		ID:          session.ID,
		ProfileID:   session.ProfileID,
		ContentType: string(session.ContentType),
		ContentID:   session.ContentID,
		StreamURL:   session.StreamURL,
		StartedAt:   session.StartedAt,
	})
}

func (h *Handler) StopSession(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	if err := h.stopSession.Execute(c.Request.Context(), userID, c.Param("sessionID")); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpresponse.SuccessResponse{
		Success: true,
		Message: "Playback session stopped successfully.",
	})
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid playback input"})
	case errors.Is(err, domain.ErrNotEntitled):
		c.JSON(http.StatusForbidden, gin.H{"error": "active playback subscription required"})
	case errors.Is(err, domain.ErrProfileNotFound), errors.Is(err, domain.ErrContentNotFound), errors.Is(err, domain.ErrSessionNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "playback resource not found"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
