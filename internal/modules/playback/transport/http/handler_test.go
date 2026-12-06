package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	"github.com/goodaarzii/Cinama/internal/modules/playback/domain"
)

type startSessionStub struct {
	userID      string
	profileID   string
	contentType domain.ContentType
	contentID   string
	session     domain.Session
	err         error
	calls       int
}

func (s *startSessionStub) Execute(_ context.Context, userID, profileID string, contentType domain.ContentType, contentID string) (domain.Session, error) {
	s.calls++
	s.userID = userID
	s.profileID = profileID
	s.contentType = contentType
	s.contentID = contentID
	return s.session, s.err
}

type stopSessionStub struct {
	userID    string
	sessionID string
	err       error
	calls     int
}

func (s *stopSessionStub) Execute(_ context.Context, userID, sessionID string) error {
	s.calls++
	s.userID = userID
	s.sessionID = sessionID
	return s.err
}

func TestStartSessionRequiresAuthenticatedUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	start := &startSessionStub{}
	router := gin.New()
	RegisterRoutes(router.Group("/playback"), NewHandler(start, &stopSessionStub{}))
	request := httptest.NewRequest(http.MethodPost, "/playback/sessions", strings.NewReader(`{"profile_id":"profile-id","content_type":"movie","content_id":"movie-id"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized || start.calls != 0 {
		t.Fatalf("status = %d, calls = %d, body = %s", response.Code, start.calls, response.Body.String())
	}
}

func TestStartSessionReturnsAuthorizedStreamAndSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	startedAt := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	start := &startSessionStub{session: domain.Session{
		ID:          "session-id",
		ProfileID:   "profile-id",
		ContentType: domain.ContentTypeMovie,
		ContentID:   "movie-id",
		StreamURL:   "https://media.example/movie/master.m3u8",
		StartedAt:   startedAt,
	}}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(identityhttp.AuthenticatedUserIDKey, "account-id")
		c.Next()
	})
	RegisterRoutes(router.Group("/playback"), NewHandler(start, &stopSessionStub{}))
	request := httptest.NewRequest(http.MethodPost, "/playback/sessions", strings.NewReader(`{"profile_id":"profile-id","content_type":"movie","content_id":"movie-id"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	var body SessionResponse
	if response.Code != http.StatusCreated || json.Unmarshal(response.Body.Bytes(), &body) != nil {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if start.calls != 1 || start.userID != "account-id" || start.contentID != "movie-id" ||
		body.ID != "session-id" || body.StreamURL != "https://media.example/movie/master.m3u8" {
		t.Fatalf("use case = %+v, response = %+v", start, body)
	}
}

func TestStopSessionUsesAuthenticatedUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stop := &stopSessionStub{}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(identityhttp.AuthenticatedUserIDKey, "account-id")
		c.Next()
	})
	RegisterRoutes(router.Group("/playback"), NewHandler(&startSessionStub{}, stop))
	request := httptest.NewRequest(http.MethodDelete, "/playback/sessions/session-id", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK || stop.calls != 1 || stop.userID != "account-id" || stop.sessionID != "session-id" {
		t.Fatalf("status = %d, use case = %+v, body = %s", response.Code, stop, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"success":true`) || !strings.Contains(response.Body.String(), `"message":"Playback session stopped successfully."`) {
		t.Fatalf("stop response should confirm success: %s", response.Body.String())
	}
}
