package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type updateTitleHandlerStub struct {
	input application.UpdateTitleInput
	id    string
	calls int
	title domain.Title
}

func (s *updateTitleHandlerStub) Execute(_ context.Context, id string, input application.UpdateTitleInput) (domain.Title, error) {
	s.calls++
	s.id = id
	s.input = input
	return s.title, nil
}

type deleteResourceHandlerStub struct {
	id    string
	calls int
	err   error
}

func (s *deleteResourceHandlerStub) Execute(_ context.Context, id string) error {
	s.calls++
	s.id = id
	return s.err
}

func TestUpdateTitleBindsPartialFieldsAndExplicitClears(t *testing.T) {
	gin.SetMode(gin.TestMode)
	useCase := &updateTitleHandlerStub{title: domain.Title{
		ID:          "title-1",
		Type:        domain.ContentTypeMovie,
		Title:       "Arrival",
		ReleaseDate: time.Date(2016, time.November, 11, 0, 0, 0, 0, time.UTC),
		Archived:    false,
	}}
	handler := NewAdminHandler(AdminUseCases{UpdateTitle: useCase})
	router := gin.New()
	RegisterAdminRoutes(router.Group("/admin/catalog"), handler)
	request := httptest.NewRequest(http.MethodPatch, "/admin/catalog/titles/title-1", strings.NewReader(
		`{"title":"Arrival","video_url":null,"is_featured":true,"genre_ids":[],"cast":[],"archived":false}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if useCase.calls != 1 || useCase.id != "title-1" || !useCase.input.Title.Set || !useCase.input.Archived.Set || *useCase.input.Archived.Value {
		t.Fatalf("bound update = %+v, id = %q, calls = %d", useCase.input, useCase.id, useCase.calls)
	}
	if !useCase.input.IsFeatured.Set || useCase.input.IsFeatured.Value == nil || !*useCase.input.IsFeatured.Value {
		t.Fatalf("is_featured should be bound as true: %+v", useCase.input.IsFeatured)
	}
	if !useCase.input.VideoURL.Set || useCase.input.VideoURL.Value != nil {
		t.Fatalf("null video URL should clear it: %+v", useCase.input.VideoURL)
	}
	if !useCase.input.GenreIDs.Set || useCase.input.GenreIDs.Value == nil || len(*useCase.input.GenreIDs.Value) != 0 {
		t.Fatalf("empty genre list should be preserved: %+v", useCase.input.GenreIDs)
	}
	if !useCase.input.Cast.Set || useCase.input.Cast.Value == nil || len(*useCase.input.Cast.Value) != 0 {
		t.Fatalf("empty cast list should be preserved: %+v", useCase.input.Cast)
	}
}

func TestUpdateTitleRejectsMalformedPatchBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	useCase := &updateTitleHandlerStub{}
	router := gin.New()
	RegisterAdminRoutes(router.Group("/admin/catalog"), NewAdminHandler(AdminUseCases{UpdateTitle: useCase}))
	request := httptest.NewRequest(http.MethodPatch, "/admin/catalog/titles/title-1", strings.NewReader(`{"genre_ids":"not-an-array"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if useCase.calls != 0 {
		t.Fatalf("update use case calls = %d, want 0", useCase.calls)
	}
}

func TestDeleteTitleReturnsClearArchiveConfirmation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	useCase := &deleteResourceHandlerStub{}
	router := gin.New()
	RegisterAdminRoutes(router.Group("/admin/catalog"), NewAdminHandler(AdminUseCases{DeleteTitle: useCase}))
	request := httptest.NewRequest(http.MethodDelete, "/admin/catalog/titles/title-1", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK || useCase.calls != 1 || useCase.id != "title-1" {
		t.Fatalf("status = %d, id = %q, calls = %d, body = %q", response.Code, useCase.id, useCase.calls, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"success":true`) || !strings.Contains(response.Body.String(), `"message":"Title archived successfully."`) {
		t.Fatalf("delete response should explain the archive: %s", response.Body.String())
	}
}
