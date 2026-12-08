package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	"github.com/goodaarzii/Cinama/internal/modules/subscription/application"
	"github.com/goodaarzii/Cinama/internal/modules/subscription/domain"
)

type ListPlansUseCase interface {
	Execute(context.Context) ([]domain.Plan, error)
}

type GetMySubscriptionUseCase interface {
	Execute(context.Context, string) (application.CurrentSubscription, error)
}

type SubscribeUseCase interface {
	Execute(context.Context, string, string) (domain.Subscription, error)
}

type CancelSubscriptionUseCase interface {
	Execute(context.Context, string) (domain.Subscription, error)
}

type Handler struct {
	listPlans         ListPlansUseCase
	getMySubscription GetMySubscriptionUseCase
	subscribe         SubscribeUseCase
	cancel            CancelSubscriptionUseCase
}

func NewHandler(
	listPlans ListPlansUseCase,
	getMySubscription GetMySubscriptionUseCase,
	subscribe SubscribeUseCase,
	cancel CancelSubscriptionUseCase,
) *Handler {
	return &Handler{
		listPlans:         listPlans,
		getMySubscription: getMySubscription,
		subscribe:         subscribe,
		cancel:            cancel,
	}
}

type PlanResponse struct {
	ID           string    `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	DurationDays int32     `json:"duration_days"`
	IsFree       bool      `json:"is_free"`
	CanPlay      bool      `json:"can_play"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type SubscriptionResponse struct {
	ID          string       `json:"id"`
	Plan        PlanResponse `json:"plan"`
	Status      string       `json:"status"`
	StartsAt    time.Time    `json:"starts_at"`
	EndsAt      time.Time    `json:"ends_at"`
	CancelledAt *time.Time   `json:"cancelled_at,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type ListPlansResponse struct {
	Plans []PlanResponse `json:"plans"`
}

type CurrentSubscriptionResponse struct {
	Subscription      *SubscriptionResponse `json:"subscription"`
	HasPlaybackAccess bool                  `json:"has_playback_access"`
}

type SubscriptionEnvelope struct {
	Subscription SubscriptionResponse `json:"subscription"`
}

type SubscribeRequest struct {
	PlanCode string `json:"plan_code" binding:"required"`
}

func (h *Handler) ListPlans(c *gin.Context) {
	plans, err := h.listPlans.Execute(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	response := ListPlansResponse{Plans: make([]PlanResponse, 0, len(plans))}
	for _, plan := range plans {
		response.Plans = append(response.Plans, toPlanResponse(plan))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) GetMySubscription(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	current, err := h.getMySubscription.Execute(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	response := CurrentSubscriptionResponse{HasPlaybackAccess: current.HasPlaybackAccess}
	if current.Subscription != nil {
		subscription := toSubscriptionResponse(*current.Subscription)
		response.Subscription = &subscription
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) Subscribe(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var request SubscribeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	subscription, err := h.subscribe.Execute(c.Request.Context(), userID, request.PlanCode)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, SubscriptionEnvelope{Subscription: toSubscriptionResponse(subscription)})
}

func (h *Handler) Cancel(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	subscription, err := h.cancel.Execute(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, SubscriptionEnvelope{Subscription: toSubscriptionResponse(subscription)})
}

func toPlanResponse(plan domain.Plan) PlanResponse {
	return PlanResponse{
		ID:           plan.ID,
		Code:         plan.Code,
		Name:         plan.Name,
		Description:  plan.Description,
		DurationDays: plan.DurationDays,
		IsFree:       plan.IsFree,
		CanPlay:      plan.CanPlay,
		CreatedAt:    plan.CreatedAt,
		UpdatedAt:    plan.UpdatedAt,
	}
}

func toSubscriptionResponse(subscription domain.Subscription) SubscriptionResponse {
	return SubscriptionResponse{
		ID:          subscription.ID,
		Plan:        toPlanResponse(subscription.Plan),
		Status:      string(subscription.Status),
		StartsAt:    subscription.StartsAt,
		EndsAt:      subscription.EndsAt,
		CancelledAt: subscription.CancelledAt,
		CreatedAt:   subscription.CreatedAt,
		UpdatedAt:   subscription.UpdatedAt,
	}
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid subscription input"})
	case errors.Is(err, domain.ErrPlanNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription plan not found"})
	case errors.Is(err, domain.ErrPlanAlreadyExists):
		c.JSON(http.StatusConflict, gin.H{"error": "subscription plan code already exists"})
	case errors.Is(err, domain.ErrSubscriptionNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "active subscription not found"})
	case errors.Is(err, domain.ErrSubscriptionAlreadyActive):
		c.JSON(http.StatusConflict, gin.H{"error": "an active subscription already exists"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
