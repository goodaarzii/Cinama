package http

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/subscription/application"
	"github.com/goodaarzii/Cinama/internal/modules/subscription/domain"
)

type CreatePlanUseCase interface {
	Execute(context.Context, application.CreatePlanInput) (domain.Plan, error)
}

type AdminHandler struct {
	createPlan CreatePlanUseCase
}

func NewAdminHandler(createPlan CreatePlanUseCase) *AdminHandler {
	return &AdminHandler{createPlan: createPlan}
}

type CreatePlanRequest struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	DurationDays int32  `json:"duration_days"`
	CanPlay      *bool  `json:"can_play"`
}

type PlanEnvelope struct {
	Plan PlanResponse `json:"plan"`
}

func (h *AdminHandler) CreatePlan(c *gin.Context) {
	var request CreatePlanRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	canPlay := true
	if request.CanPlay != nil {
		canPlay = *request.CanPlay
	}
	plan, err := h.createPlan.Execute(c.Request.Context(), application.CreatePlanInput{
		Code:         request.Code,
		Name:         request.Name,
		Description:  request.Description,
		DurationDays: request.DurationDays,
		CanPlay:      canPlay,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, PlanEnvelope{Plan: toPlanResponse(plan)})
}
