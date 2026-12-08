package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/subscription/domain"
)

type SubscriptionRepository interface {
	ListPlans(context.Context) ([]domain.Plan, error)
	CreatePlan(context.Context, CreatePlanInput) (domain.Plan, error)
	Create(context.Context, string, string) (domain.Subscription, error)
	GetLatestByUserID(context.Context, string) (*domain.Subscription, error)
	CancelLatest(context.Context, string) (domain.Subscription, error)
	HasPlaybackEntitlement(context.Context, string) (bool, error)
}
