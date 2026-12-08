package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	"github.com/goodaarzii/Cinama/internal/modules/subscription/application"
	"github.com/goodaarzii/Cinama/internal/modules/subscription/domain"
)

type listPlansStub struct{}

func (listPlansStub) Execute(context.Context) ([]domain.Plan, error) {
	return []domain.Plan{{Code: "free", Name: "Free Demo"}}, nil
}

type getMySubscriptionStub struct{}

func (getMySubscriptionStub) Execute(context.Context, string) (application.CurrentSubscription, error) {
	return application.CurrentSubscription{}, nil
}

type subscribeStub struct {
	userID   string
	planCode string
	err      error
}

func (s *subscribeStub) Execute(_ context.Context, userID, planCode string) (domain.Subscription, error) {
	s.userID = userID
	s.planCode = planCode
	if s.err != nil {
		return domain.Subscription{}, s.err
	}
	return domain.Subscription{UserID: userID, Plan: domain.Plan{Code: planCode}}, nil
}

type cancelStub struct{}

func (cancelStub) Execute(context.Context, string) (domain.Subscription, error) {
	return domain.Subscription{}, nil
}

type createPlanStub struct {
	input application.CreatePlanInput
	err   error
}

func (s *createPlanStub) Execute(_ context.Context, input application.CreatePlanInput) (domain.Plan, error) {
	s.input = input
	if s.err != nil {
		return domain.Plan{}, s.err
	}
	return domain.Plan{ID: "plan-id", Code: input.Code, Name: input.Name, DurationDays: input.DurationDays, IsFree: true, CanPlay: input.CanPlay}, nil
}

func TestSubscribeUsesAuthenticatedUserIDAndReturnsCreated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	subscribe := &subscribeStub{}
	handler := NewHandler(listPlansStub{}, getMySubscriptionStub{}, subscribe, cancelStub{})
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodPost, "/subscriptions/subscribe", strings.NewReader(`{"plan_code":"free"}`))
	context.Request.Header.Set("Content-Type", "application/json")
	context.Set(identityhttp.AuthenticatedUserIDKey, "account-from-jwt")

	handler.Subscribe(context)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if subscribe.userID != "account-from-jwt" || subscribe.planCode != "free" {
		t.Fatalf("subscribe args = (%q, %q), want (%q, %q)", subscribe.userID, subscribe.planCode, "account-from-jwt", "free")
	}
}

func TestSubscribeMapsAlreadyActiveToConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	subscribe := &subscribeStub{err: domain.ErrSubscriptionAlreadyActive}
	handler := NewHandler(listPlansStub{}, getMySubscriptionStub{}, subscribe, cancelStub{})
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodPost, "/subscriptions/subscribe", strings.NewReader(`{"plan_code":"free"}`))
	context.Request.Header.Set("Content-Type", "application/json")
	context.Set(identityhttp.AuthenticatedUserIDKey, "account-from-jwt")

	handler.Subscribe(context)

	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusConflict, response.Body.String())
	}
}

func TestGetMySubscriptionRequiresAuthenticatedUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(listPlansStub{}, getMySubscriptionStub{}, &subscribeStub{}, cancelStub{})
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodGet, "/subscriptions/me", nil)

	handler.GetMySubscription(context)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestListPlansReturnsPublicPlanList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(listPlansStub{}, getMySubscriptionStub{}, &subscribeStub{}, cancelStub{})
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodGet, "/subscriptions/plans", nil)

	handler.ListPlans(context)

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"code":"free"`) {
		t.Fatalf("response = %d %s, want plan list with free plan", response.Code, response.Body.String())
	}
}

func TestAdminCreatePlanReturnsCreatedFreePlan(t *testing.T) {
	gin.SetMode(gin.TestMode)
	createPlan := &createPlanStub{}
	handler := NewAdminHandler(createPlan)
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodPost, "/admin/subscriptions/plans", strings.NewReader(`{"code":"free","name":"Free Demo","description":"Demo access","duration_days":30,"can_play":true}`))
	context.Request.Header.Set("Content-Type", "application/json")

	handler.CreatePlan(context)

	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"is_free":true`) {
		t.Fatalf("response = %d %s, want created free plan", response.Code, response.Body.String())
	}
	if createPlan.input.Code != "free" || createPlan.input.DurationDays != 30 || !createPlan.input.CanPlay {
		t.Fatalf("create plan input = %+v", createPlan.input)
	}
}

func TestAdminCreatePlanDefaultsPlaybackAccessToEnabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	createPlan := &createPlanStub{}
	handler := NewAdminHandler(createPlan)
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodPost, "/admin/subscriptions/plans", strings.NewReader(`{"code":"free","name":"Free Demo","duration_days":30}`))
	context.Request.Header.Set("Content-Type", "application/json")

	handler.CreatePlan(context)

	if response.Code != http.StatusCreated || !createPlan.input.CanPlay {
		t.Fatalf("response = %d %s, can play = %v; want playback enabled by default", response.Code, response.Body.String(), createPlan.input.CanPlay)
	}
}

func TestAdminCreatePlanMapsDuplicateCodeToConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewAdminHandler(&createPlanStub{err: domain.ErrPlanAlreadyExists})
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodPost, "/admin/subscriptions/plans", strings.NewReader(`{"code":"free","name":"Free Demo","duration_days":30}`))
	context.Request.Header.Set("Content-Type", "application/json")

	handler.CreatePlan(context)

	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusConflict, response.Body.String())
	}
}

func TestWriteErrorDoesNotExposeInternalErrorDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodGet, "/subscriptions/me", nil)

	writeError(context, errors.New("database connection secret"))

	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "database connection secret") {
		t.Fatalf("response = %d %s, expected generic internal error", response.Code, response.Body.String())
	}
}
