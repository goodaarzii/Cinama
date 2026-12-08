package application

import (
	"context"
	"strings"

	"github.com/goodaarzii/Cinama/internal/modules/subscription/domain"
)

type CreatePlanInput struct {
	Code         string
	Name         string
	Description  string
	DurationDays int32
	CanPlay      bool
}

type CreatePlanUseCase struct {
	subscriptions SubscriptionRepository
}

func NewCreatePlanUseCase(subscriptions SubscriptionRepository) *CreatePlanUseCase {
	return &CreatePlanUseCase{subscriptions: subscriptions}
}

func (uc *CreatePlanUseCase) Execute(ctx context.Context, input CreatePlanInput) (domain.Plan, error) {
	input.Code = strings.ToLower(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	if input.Code == "" || len(input.Code) > 50 || !planCodePattern.MatchString(input.Code) ||
		input.Name == "" || len(input.Name) > 100 || len(input.Description) > 2000 ||
		input.DurationDays < 1 || input.DurationDays > 3650 {
		return domain.Plan{}, domain.ErrInvalidInput
	}
	return uc.subscriptions.CreatePlan(ctx, input)
}
