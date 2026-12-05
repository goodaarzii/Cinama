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
