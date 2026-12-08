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
	planInput    CreatePlanInput
	planCalls    int
	planErr      error
	subscription *domain.Subscription
}

func (r *subscriptionTestRepository) ListPlans(context.Context) ([]domain.Plan, error) {
	return nil, nil
}

func (r *subscriptionTestRepository) CreatePlan(_ context.Context, input CreatePlanInput) (domain.Plan, error) {
	r.planCalls++
	r.planInput = input
	if r.planErr != nil {
		return domain.Plan{}, r.planErr
	}
	return domain.Plan{Code: input.Code, Name: input.Name, IsFree: true}, nil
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

func TestCreatePlanNormalizesFreePlanInput(t *testing.T) {
	repository := &subscriptionTestRepository{}
	useCase := NewCreatePlanUseCase(repository)
	_, err := useCase.Execute(context.Background(), CreatePlanInput{
		Code:         " FREE ",
		Name:         " Free Demo ",
		Description:  " Demo access ",
		DurationDays: 30,
		CanPlay:      true,
	})
	if err != nil {
		t.Fatalf("CreatePlan returned an error: %v", err)
	}
	if repository.planInput.Code != "free" || repository.planInput.Name != "Free Demo" || repository.planInput.Description != "Demo access" || repository.planCalls != 1 {
		t.Fatalf("normalized plan = %+v, calls = %d", repository.planInput, repository.planCalls)
	}
}

func TestCreatePlanRejectsInvalidInputBeforePersistence(t *testing.T) {
	tests := []CreatePlanInput{
		{Code: "bad code", Name: "Free", DurationDays: 30},
		{Code: "free", Name: " ", DurationDays: 30},
		{Code: "free", Name: "Free", DurationDays: 0},
		{Code: "free", Name: "Free", DurationDays: 3651},
	}
	for _, input := range tests {
		repository := &subscriptionTestRepository{}
		_, err := NewCreatePlanUseCase(repository).Execute(context.Background(), input)
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("CreatePlan(%+v) error = %v, want invalid input", input, err)
		}
		if repository.planCalls != 0 {
			t.Errorf("repository called for invalid plan input %+v", input)
		}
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
