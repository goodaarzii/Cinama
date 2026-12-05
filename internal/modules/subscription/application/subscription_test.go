package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/subscription/domain"
)

type subscriptionTestRepository struct {
	userID       string
	planCode     string
	createCalls  int
	subscription *domain.Subscription
}

func (r *subscriptionTestRepository) ListPlans(context.Context) ([]domain.Plan, error) {
	return nil, nil
}

func (r *subscriptionTestRepository) Create(_ context.Context, userID, planCode string) (domain.Subscription, error) {
	r.createCalls++
	r.userID = userID
	r.planCode = planCode
	return domain.Subscription{UserID: userID, Plan: domain.Plan{Code: planCode}}, nil
}

func (r *subscriptionTestRepository) GetLatestByUserID(_ context.Context, userID string) (*domain.Subscription, error) {
	r.userID = userID
	return r.subscription, nil
}

func (r *subscriptionTestRepository) CancelLatest(_ context.Context, userID string) (domain.Subscription, error) {
	r.userID = userID
	return domain.Subscription{UserID: userID}, nil
}

func (r *subscriptionTestRepository) HasPlaybackEntitlement(context.Context, string) (bool, error) {
	return false, nil
}

func TestSubscribeNormalizesPlanCodeAndScopesToAccount(t *testing.T) {
	repository := &subscriptionTestRepository{}
	useCase := NewSubscribeUseCase(repository)

	_, err := useCase.Execute(context.Background(), " account-1 ", " FREE ")
	if err != nil {
		t.Fatalf("Subscribe returned an error: %v", err)
	}
	if repository.userID != "account-1" || repository.planCode != "free" {
		t.Fatalf("repository args = (%q, %q), want (%q, %q)", repository.userID, repository.planCode, "account-1", "free")
	}
}

func TestSubscribeRejectsInvalidPlanCodeBeforePersistence(t *testing.T) {
	repository := &subscriptionTestRepository{}
	useCase := NewSubscribeUseCase(repository)

	_, err := useCase.Execute(context.Background(), "account-1", "not a plan")
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("Subscribe error = %v, want %v", err, domain.ErrInvalidInput)
	}
	if repository.createCalls != 0 {
		t.Fatal("subscription repository was called for an invalid plan code")
	}
}

func TestGetMySubscriptionReportsPlaybackAccessOnlyForActiveUnexpiredPlan(t *testing.T) {
	now := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		subscription *domain.Subscription
		wantAccess   bool
	}{
		{name: "no subscription"},
		{
			name: "active subscription",
			subscription: &domain.Subscription{
				Status: domain.SubscriptionStatusActive,
				Plan:   domain.Plan{CanPlay: true},
				EndsAt: now.Add(time.Hour),
			},
			wantAccess: true,
		},
		{
			name: "expired subscription",
			subscription: &domain.Subscription{
				Status: domain.SubscriptionStatusExpired,
				Plan:   domain.Plan{CanPlay: true},
				EndsAt: now.Add(-time.Hour),
			},
		},
		{
			name: "plan does not allow playback",
			subscription: &domain.Subscription{
				Status: domain.SubscriptionStatusActive,
				Plan:   domain.Plan{CanPlay: false},
				EndsAt: now.Add(time.Hour),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &subscriptionTestRepository{subscription: test.subscription}
			useCase := NewGetMySubscriptionUseCase(repository)
			useCase.now = func() time.Time { return now }

			current, err := useCase.Execute(context.Background(), "account-1")
			if err != nil {
				t.Fatalf("GetMySubscription returned an error: %v", err)
			}
			if current.HasPlaybackAccess != test.wantAccess {
				t.Fatalf("HasPlaybackAccess = %t, want %t", current.HasPlaybackAccess, test.wantAccess)
			}
		})
	}
}

func TestCancelSubscriptionUsesAuthenticatedAccountID(t *testing.T) {
	repository := &subscriptionTestRepository{}
	useCase := NewCancelSubscriptionUseCase(repository)

	_, err := useCase.Execute(context.Background(), "account-1")
	if err != nil {
		t.Fatalf("CancelSubscription returned an error: %v", err)
	}
	if repository.userID != "account-1" {
		t.Fatalf("repository account ID = %q, want %q", repository.userID, "account-1")
	}
}
