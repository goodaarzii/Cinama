package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/library/domain"
)

type listCollectionStub struct {
	userID     string
	profileID  string
	collection domain.Collection
	titles     []domain.SavedTitle
	err        error
}

func (s *listCollectionStub) Execute(
	_ context.Context,
	userID, profileID string,
	collection domain.Collection,
) ([]domain.SavedTitle, error) {
	s.userID, s.profileID, s.collection = userID, profileID, collection
	return s.titles, s.err
}

type addCollectionStub struct {
	userID     string
	profileID  string
	titleID    string
	collection domain.Collection
	added      bool
	err        error
}

func (s *addCollectionStub) Execute(
	_ context.Context,
	userID, profileID, titleID string,
	collection domain.Collection,
) (bool, error) {
	s.userID, s.profileID, s.titleID, s.collection = userID, profileID, titleID, collection
	return s.added, s.err
}

type removeCollectionStub struct{}

func (removeCollectionStub) Execute(context.Context, string, string, string, domain.Collection) error {
	return nil
}

type tokenVerifierStub struct{}

func (tokenVerifierStub) Verify(token string) (string, error) {
	if token != "valid-token" {
		return "", errors.New("invalid token")
	}
	return "authenticated-user", nil
}

func TestAddFavoriteUsesAuthenticatedAccountAndProfilePath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	add := &addCollectionStub{added: true}
	handler := NewHandler(&listCollectionStub{}, add, removeCollectionStub{})
	router := gin.New()
	RegisterRoutes(router.Group("/profiles"), handler, tokenVerifierStub{})

	request := httptest.NewRequest(
		http.MethodPost,
		"/profiles/profile-42/favorites",
		strings.NewReader(`{"title_id":"title-9","user_id":"attacker"}`),
	)
	request.Header.Set("Authorization", "Bearer valid-token")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if add.userID != "authenticated-user" || add.profileID != "profile-42" || add.titleID != "title-9" {
		t.Fatalf("use case received user/profile/title = %q/%q/%q", add.userID, add.profileID, add.titleID)
	}
	if add.collection != domain.CollectionFavorites {
		t.Fatalf("collection = %q, want favorites", add.collection)
	}
}

func TestListWatchlistReturnsEmptyArrayAndUsesProfileID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	list := &listCollectionStub{titles: []domain.SavedTitle{}}
	handler := NewHandler(list, &addCollectionStub{}, removeCollectionStub{})
	router := gin.New()
	RegisterRoutes(router.Group("/profiles"), handler, tokenVerifierStub{})

	request := httptest.NewRequest(http.MethodGet, "/profiles/profile-12/watchlist", nil)
	request.Header.Set("Authorization", "Bearer valid-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"titles":[]`) {
		t.Fatalf("response should contain an empty titles array: %s", response.Body.String())
	}
	if list.userID != "authenticated-user" || list.profileID != "profile-12" || list.collection != domain.CollectionWatchlist {
		t.Fatalf("use case received user/profile/collection = %q/%q/%q", list.userID, list.profileID, list.collection)
	}
}

func TestCollectionErrorsMapToNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	list := &listCollectionStub{err: domain.ErrProfileNotFound}
	handler := NewHandler(list, &addCollectionStub{}, removeCollectionStub{})
	router := gin.New()
	RegisterRoutes(router.Group("/profiles"), handler, tokenVerifierStub{})

	request := httptest.NewRequest(http.MethodGet, "/profiles/not-owned/favorites", nil)
	request.Header.Set("Authorization", "Bearer valid-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusNotFound, response.Body.String())
	}
}
