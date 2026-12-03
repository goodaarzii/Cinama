package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
)

type createProfileUseCaseStub struct {
	userID string
}

func (s *createProfileUseCaseStub) Execute(
	_ context.Context,
	userID string,
	name string,
) (domain.Profile, error) {
	s.userID = userID
	return domain.Profile{ID: "profile-1", UserID: userID, Name: name}, nil
}

type listProfilesUseCaseStub struct{}

func (listProfilesUseCaseStub) Execute(context.Context, string) ([]domain.Profile, error) {
	return []domain.Profile{}, nil
}

type getProfileUseCaseStub struct{}

func (getProfileUseCaseStub) Execute(
	_ context.Context,
	userID string,
	profileID string,
) (domain.Profile, error) {
	return domain.Profile{ID: profileID, UserID: userID}, nil
}

type updateProfileUseCaseStub struct{}

func (updateProfileUseCaseStub) Execute(
	_ context.Context,
	userID string,
	profileID string,
	name string,
) (domain.Profile, error) {
	return domain.Profile{ID: profileID, UserID: userID, Name: name}, nil
}

type deleteProfileUseCaseStub struct{}

func (deleteProfileUseCaseStub) Execute(context.Context, string, string) error {
	return nil
}

type tokenVerifierStub struct{}

func (tokenVerifierStub) Verify(token string) (string, error) {
	if token != "valid-token" {
		return "", errors.New("invalid token")
	}
	return "authenticated-account", nil
}

func TestCreateUsesAuthenticatedAccountID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	createUseCase := &createProfileUseCaseStub{}
	handler := NewHandler(
		createUseCase,
		listProfilesUseCaseStub{},
		getProfileUseCaseStub{},
		updateProfileUseCaseStub{},
		deleteProfileUseCaseStub{},
	)
	router := gin.New()
	RegisterRoutes(router.Group("/profiles"), handler, tokenVerifierStub{})

	request := httptest.NewRequest(
		http.MethodPost,
		"/profiles",
		strings.NewReader(`{"name":"Family","user_id":"attacker-account"}`),
	)
	request.Header.Set("Authorization", "Bearer valid-token")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if createUseCase.userID != "authenticated-account" {
		t.Fatalf("account ID passed to use case = %q, want JWT account ID", createUseCase.userID)
	}
}

func TestCreateRequiresAuthentication(t *testing.T) {
	gin.SetMode(gin.TestMode)
	createUseCase := &createProfileUseCaseStub{}
	handler := NewHandler(
		createUseCase,
		listProfilesUseCaseStub{},
		getProfileUseCaseStub{},
		updateProfileUseCaseStub{},
		deleteProfileUseCaseStub{},
	)
	router := gin.New()
	RegisterRoutes(router.Group("/profiles"), handler, tokenVerifierStub{})

	request := httptest.NewRequest(http.MethodPost, "/profiles", strings.NewReader(`{"name":"Family"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	if createUseCase.userID != "" {
		t.Fatal("profile creation ran without authentication")
	}
}
