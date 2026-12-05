package application

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/subscription/domain"
)

var planCodePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type ListPlansUseCase struct {
	subscriptions SubscriptionRepository
}

func NewListPlansUseCase(subscriptions SubscriptionRepository) *ListPlansUseCase {
	return &ListPlansUseCase{subscriptions: subscriptions}
}

func (uc *ListPlansUseCase) Execute(ctx context.Context) ([]domain.Plan, error) {
	return uc.subscriptions.ListPlans(ctx)
}

type SubscribeUseCase struct {
	subscriptions SubscriptionRepository
}

func NewSubscribeUseCase(subscriptions SubscriptionRepository) *SubscribeUseCase {
	return &SubscribeUseCase{subscriptions: subscriptions}
}

func (uc *SubscribeUseCase) Execute(ctx context.Context, userID, planCode string) (domain.Subscription, error) {
	userID = strings.TrimSpace(userID)
	planCode = strings.ToLower(strings.TrimSpace(planCode))
	if userID == "" || len(planCode) > 50 || !planCodePattern.MatchString(planCode) {
		return domain.Subscription{}, domain.ErrInvalidInput
	}
	return uc.subscriptions.Create(ctx, userID, planCode)
}

type CurrentSubscription struct {
	Subscription      *domain.Subscription
	HasPlaybackAccess bool
}

type GetMySubscriptionUseCase struct {
	subscriptions SubscriptionRepository
	now           func() time.Time
}

func NewGetMySubscriptionUseCase(subscriptions SubscriptionRepository) *GetMySubscriptionUseCase {
	return &GetMySubscriptionUseCase{subscriptions: subscriptions, now: time.Now}
}

func (uc *GetMySubscriptionUseCase) Execute(ctx context.Context, userID string) (CurrentSubscription, error) {
	subscription, err := uc.subscriptions.GetLatestByUserID(ctx, strings.TrimSpace(userID))
	if err != nil {
		return CurrentSubscription{}, err
	}
	if subscription == nil {
		return CurrentSubscription{}, nil
	}
	return CurrentSubscription{
		Subscription:      subscription,
		HasPlaybackAccess: subscription.HasPlaybackAccess(uc.now()),
	}, nil
}

type CancelSubscriptionUseCase struct {
	subscriptions SubscriptionRepository
}

func NewCancelSubscriptionUseCase(subscriptions SubscriptionRepository) *CancelSubscriptionUseCase {
	return &CancelSubscriptionUseCase{subscriptions: subscriptions}
}

func (uc *CancelSubscriptionUseCase) Execute(ctx context.Context, userID string) (domain.Subscription, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return domain.Subscription{}, domain.ErrInvalidInput
	}
	return uc.subscriptions.CancelLatest(ctx, userID)
}

type CheckPlaybackEntitlementUseCase struct {
	subscriptions SubscriptionRepository
}

func NewCheckPlaybackEntitlementUseCase(subscriptions SubscriptionRepository) *CheckPlaybackEntitlementUseCase {
	return &CheckPlaybackEntitlementUseCase{subscriptions: subscriptions}
}

func (uc *CheckPlaybackEntitlementUseCase) Execute(ctx context.Context, userID string) (bool, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return false, domain.ErrInvalidInput
	}
	return uc.subscriptions.HasPlaybackEntitlement(ctx, userID)
}
