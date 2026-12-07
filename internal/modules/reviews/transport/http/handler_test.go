package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	"github.com/goodaarzii/Cinama/internal/modules/reviews/domain"
)

type reviewHandlerStub struct {
	userID, profileID, titleID string
	rating                     int32
	page, pageSize             int32
	sort                       domain.ReviewSort
	body                       string
	listCalls, createCalls     int
	list                       domain.ReviewList
	review                     domain.Review
}

func (s *reviewHandlerStub) Execute(_ context.Context, titleID string, page, pageSize int32, sort domain.ReviewSort) (domain.ReviewList, error) {
	s.listCalls++
	s.titleID = titleID
	s.page, s.pageSize = page, pageSize
	s.sort = sort
	return s.list, nil
}

func (s *reviewHandlerStub) ExecuteCreate(_ context.Context, userID, profileID, titleID string, rating int32, body string) (domain.Review, error) {
	s.createCalls++
	s.userID, s.profileID, s.titleID, s.rating, s.body = userID, profileID, titleID, rating, body
	return s.review, nil
}

func (s *reviewHandlerStub) ExecuteUpdate(context.Context, string, string, string, int32, string) (domain.Review, error) {
	return s.review, nil
}

func (s *reviewHandlerStub) ExecuteDelete(context.Context, string, string, string) error {
	return nil
}

type createReviewStub struct{ *reviewHandlerStub }

func (s createReviewStub) Execute(ctx context.Context, userID, profileID, titleID string, rating int32, body string) (domain.Review, error) {
	return s.reviewHandlerStub.ExecuteCreate(ctx, userID, profileID, titleID, rating, body)
}

type getOwnReviewStub struct{ *reviewHandlerStub }

func (s getOwnReviewStub) Execute(_ context.Context, userID, profileID, titleID string) (domain.Review, error) {
	s.userID, s.profileID, s.titleID = userID, profileID, titleID
	return s.review, nil
}

type updateReviewStub struct{ *reviewHandlerStub }

func (s updateReviewStub) Execute(ctx context.Context, userID, profileID, titleID string, rating int32, body string) (domain.Review, error) {
	return s.reviewHandlerStub.ExecuteUpdate(ctx, userID, profileID, titleID, rating, body)
}

type deleteReviewStub struct{ *reviewHandlerStub }

func (s deleteReviewStub) Execute(ctx context.Context, userID, profileID, titleID string) error {
	return s.reviewHandlerStub.ExecuteDelete(ctx, userID, profileID, titleID)
}

type reviewTokenVerifier struct{}

func (reviewTokenVerifier) Verify(token string) (string, error) {
	if token != "review-token" {
		return "", domain.ErrInvalidInput
	}
	return "authenticated-user", nil
}

func TestListReviewsReturnsSummaryAndPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := &reviewHandlerStub{list: domain.ReviewList{
		AverageRating: 4.5,
		ReviewCount:   2,
		Reviews:       []domain.Review{{ID: "review-id", TitleID: "title-id", ProfileID: "profile-id", ProfileName: "Alex", Rating: 5, Body: "Great."}},
		Pagination:    domain.Pagination{Page: 2, PageSize: 5, TotalCount: 2, TotalPages: 1},
	}}
	handler := NewHandler(stub, getOwnReviewStub{stub}, createReviewStub{stub}, updateReviewStub{stub}, deleteReviewStub{stub})
	router := gin.New()
	RegisterPublicRoutes(router.Group("/catalog"), handler)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/catalog/titles/title-id/reviews?page=2&page_size=5&sort=highest", nil))

	var body ListReviewsResponse
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &body) != nil {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if stub.listCalls != 1 || stub.titleID != "title-id" || stub.page != 2 || stub.pageSize != 5 || stub.sort != domain.ReviewSortHighest || body.AverageRating != 4.5 || body.ReviewCount != 2 || len(body.Reviews) != 1 || body.Reviews[0].ProfileName != "Alex" {
		t.Fatalf("list use case = %+v, response = %+v", stub, body)
	}
}

func TestCreateReviewRequiresAuthenticationAndUsesJWTIdentity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := &reviewHandlerStub{review: domain.Review{ID: "review-id", Rating: 5, Body: "Lovely."}}
	handler := NewHandler(stub, getOwnReviewStub{stub}, createReviewStub{stub}, updateReviewStub{stub}, deleteReviewStub{stub})
	router := gin.New()
	RegisterProfileRoutes(router.Group("/profiles"), handler, reviewTokenVerifier{})

	unauthorized := httptest.NewRecorder()
	unauthorizedRequest := httptest.NewRequest(http.MethodPost, "/profiles/profile-id/reviews/title-id", strings.NewReader(`{"rating":5}`))
	unauthorizedRequest.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(unauthorized, unauthorizedRequest)
	if unauthorized.Code != http.StatusUnauthorized || stub.createCalls != 0 {
		t.Fatalf("unauthenticated status = %d, calls = %d", unauthorized.Code, stub.createCalls)
	}
	unauthorizedGet := httptest.NewRecorder()
	router.ServeHTTP(unauthorizedGet, httptest.NewRequest(http.MethodGet, "/profiles/profile-id/reviews/title-id", nil))
	if unauthorizedGet.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated get-own-review status = %d, want %d", unauthorizedGet.Code, http.StatusUnauthorized)
	}

	getOwnRequest := httptest.NewRequest(http.MethodGet, "/profiles/profile-id/reviews/title-id", nil)
	getOwnRequest.Header.Set("Authorization", "Bearer review-token")
	getOwnResponse := httptest.NewRecorder()
	router.ServeHTTP(getOwnResponse, getOwnRequest)
	if getOwnResponse.Code != http.StatusOK || stub.userID != "authenticated-user" || stub.profileID != "profile-id" || stub.titleID != "title-id" {
		t.Fatalf("get own review status = %d, use case = %+v", getOwnResponse.Code, stub)
	}

	request := httptest.NewRequest(http.MethodPost, "/profiles/profile-id/reviews/title-id", strings.NewReader(`{"rating":5,"body":" Lovely. "}`))
	request.Header.Set("Authorization", "Bearer review-token")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated || stub.createCalls != 1 || stub.userID != "authenticated-user" || stub.profileID != "profile-id" || stub.titleID != "title-id" || stub.rating != 5 || stub.body != " Lovely. " {
		t.Fatalf("status = %d, use case = %+v, body = %s", response.Code, stub, response.Body.String())
	}
}

func TestCreateReviewRejectsInvalidRating(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stub := &reviewHandlerStub{}
	handler := NewHandler(stub, getOwnReviewStub{stub}, createReviewStub{stub}, updateReviewStub{stub}, deleteReviewStub{stub})
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(identityhttp.AuthenticatedUserIDKey, "authenticated-user")
		c.Next()
	})
	router.POST("/profiles/:profileID/reviews/:titleID", handler.CreateReview)
	request := httptest.NewRequest(http.MethodPost, "/profiles/profile-id/reviews/title-id", strings.NewReader(`{"rating":6}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || stub.createCalls != 0 {
		t.Fatalf("status = %d, calls = %d, body = %s", response.Code, stub.createCalls, response.Body.String())
	}
}
