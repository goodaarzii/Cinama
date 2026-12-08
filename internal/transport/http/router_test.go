package httptransport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type routerTestTokenVerifier struct{}

func (routerTestTokenVerifier) Verify(token string) (string, error) {
	if token != "regular-user-token" {
		return "", errors.New("invalid token")
	}
	return "regular-user-id", nil
}

type routerTestRoleReader struct{}

func (routerTestRoleReader) GetRoleByID(_ context.Context, userID string) (domain.Role, error) {
	if userID != "regular-user-id" {
		return "", domain.ErrUserNotFound
	}
	return domain.RoleUser, nil
}

func TestAPIDocumentationEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, routerTestTokenVerifier{}, routerTestRoleReader{})

	docsResponse := httptest.NewRecorder()
	router.ServeHTTP(docsResponse, httptest.NewRequest(http.MethodGet, "/docs", nil))
	if docsResponse.Code != http.StatusOK || !strings.Contains(docsResponse.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("GET /docs status/content-type = %d/%q", docsResponse.Code, docsResponse.Header().Get("Content-Type"))
	}
	if !strings.Contains(docsResponse.Body.String(), "SwaggerUIBundle") || !strings.Contains(docsResponse.Body.String(), "/openapi.yaml") {
		t.Fatalf("GET /docs did not provide the Swagger UI page: %s", docsResponse.Body.String())
	}

	specResponse := httptest.NewRecorder()
	router.ServeHTTP(specResponse, httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil))
	if specResponse.Code != http.StatusOK || !strings.Contains(specResponse.Header().Get("Content-Type"), "application/yaml") {
		t.Fatalf("GET /openapi.yaml status/content-type = %d/%q", specResponse.Code, specResponse.Header().Get("Content-Type"))
	}
	for _, expected := range []string{"openapi: 3.1.0", "/api/v1/auth/login", "/api/v1/playback/sessions"} {
		if !strings.Contains(specResponse.Body.String(), expected) {
			t.Errorf("OpenAPI document is missing %q", expected)
		}
	}
}

func TestAdminCatalogWritesRequireAdminAuthentication(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, routerTestTokenVerifier{}, routerTestRoleReader{})

	tests := []struct {
		name          string
		method        string
		path          string
		authorization string
		status        int
	}{
		{name: "create without token", method: http.MethodPost, path: "/api/v1/admin/catalog/titles", status: http.StatusUnauthorized},
		{name: "create as regular user", method: http.MethodPost, path: "/api/v1/admin/catalog/titles", authorization: "Bearer regular-user-token", status: http.StatusForbidden},
		{name: "admin title list without token", method: http.MethodGet, path: "/api/v1/admin/catalog/titles", status: http.StatusUnauthorized},
		{name: "admin title list as regular user", method: http.MethodGet, path: "/api/v1/admin/catalog/titles", authorization: "Bearer regular-user-token", status: http.StatusForbidden},
		{name: "admin title detail without token", method: http.MethodGet, path: "/api/v1/admin/catalog/titles/title-id", status: http.StatusUnauthorized},
		{name: "admin series reads without token", method: http.MethodGet, path: "/api/v1/admin/catalog/titles/title-id/seasons?include_archived=true", status: http.StatusUnauthorized},
		{name: "admin episodes without token", method: http.MethodGet, path: "/api/v1/admin/catalog/seasons/season-id/episodes?include_archived=true", status: http.StatusUnauthorized},
		{name: "update without token", method: http.MethodPatch, path: "/api/v1/admin/catalog/titles/title-id", status: http.StatusUnauthorized},
		{name: "update as regular user", method: http.MethodPatch, path: "/api/v1/admin/catalog/titles/title-id", authorization: "Bearer regular-user-token", status: http.StatusForbidden},
		{name: "delete without token", method: http.MethodDelete, path: "/api/v1/admin/catalog/genres/genre-id", status: http.StatusUnauthorized},
		{name: "delete as regular user", method: http.MethodDelete, path: "/api/v1/admin/catalog/genres/genre-id", authorization: "Bearer regular-user-token", status: http.StatusForbidden},
		{name: "create image without token", method: http.MethodPost, path: "/api/v1/admin/catalog/titles/title-id/images", status: http.StatusUnauthorized},
		{name: "create image as regular user", method: http.MethodPost, path: "/api/v1/admin/catalog/titles/title-id/images", authorization: "Bearer regular-user-token", status: http.StatusForbidden},
		{name: "create subscription plan without token", method: http.MethodPost, path: "/api/v1/admin/subscriptions/plans", status: http.StatusUnauthorized},
		{name: "create subscription plan as regular user", method: http.MethodPost, path: "/api/v1/admin/subscriptions/plans", authorization: "Bearer regular-user-token", status: http.StatusForbidden},
		{name: "delete image without token", method: http.MethodDelete, path: "/api/v1/admin/catalog/images/image-id", status: http.StatusUnauthorized},
		{name: "delete image as regular user", method: http.MethodDelete, path: "/api/v1/admin/catalog/images/image-id", authorization: "Bearer regular-user-token", status: http.StatusForbidden},
		{name: "get subscription without token", method: http.MethodGet, path: "/api/v1/subscriptions/me", status: http.StatusUnauthorized},
		{name: "subscribe without token", method: http.MethodPost, path: "/api/v1/subscriptions/subscribe", status: http.StatusUnauthorized},
		{name: "cancel subscription without token", method: http.MethodPost, path: "/api/v1/subscriptions/cancel", status: http.StatusUnauthorized},
		{name: "start playback without token", method: http.MethodPost, path: "/api/v1/playback/sessions", status: http.StatusUnauthorized},
		{name: "stop playback without token", method: http.MethodDelete, path: "/api/v1/playback/sessions/session-id", status: http.StatusUnauthorized},
		{name: "list favorites without token", method: http.MethodGet, path: "/api/v1/profiles/profile-id/favorites", status: http.StatusUnauthorized},
		{name: "add favorite without token", method: http.MethodPost, path: "/api/v1/profiles/profile-id/favorites", status: http.StatusUnauthorized},
		{name: "remove favorite without token", method: http.MethodDelete, path: "/api/v1/profiles/profile-id/favorites/title-id", status: http.StatusUnauthorized},
		{name: "list watchlist without token", method: http.MethodGet, path: "/api/v1/profiles/profile-id/watchlist", status: http.StatusUnauthorized},
		{name: "add watchlist item without token", method: http.MethodPost, path: "/api/v1/profiles/profile-id/watchlist", status: http.StatusUnauthorized},
		{name: "remove watchlist item without token", method: http.MethodDelete, path: "/api/v1/profiles/profile-id/watchlist/title-id", status: http.StatusUnauthorized},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			if test.authorization != "" {
				request.Header.Set("Authorization", test.authorization)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != test.status {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, test.status, response.Body.String())
			}
		})
	}
}
