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

type adminTitleListStub struct {
	filter          application.TitleFilter
	page            application.PageRequest
	includeArchived bool
	titles          []domain.Title
}

func (s *adminTitleListStub) Execute(_ context.Context, filter application.TitleFilter, page application.PageRequest, includeArchived bool) ([]domain.Title, application.PageMetadata, error) {
	s.filter = filter
	s.page = page
	s.includeArchived = includeArchived
	return s.titles, application.PageMetadata{Page: 1, PageSize: 20, TotalCount: int64(len(s.titles)), TotalPages: 1}, nil
}

type adminTitleGetStub struct {
	title domain.Title
}

func (s adminTitleGetStub) Execute(context.Context, string) (domain.Title, error) {
	return s.title, nil
}

func TestAdminTitleListIncludesVideoAndArchivedFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	streamURL := "https://media.example/master.m3u8"
	list := &adminTitleListStub{titles: []domain.Title{{
		ID:          "title-id",
		Type:        domain.ContentTypeMovie,
		Title:       "Hidden title",
		ReleaseDate: time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC),
		VideoURL:    &streamURL,
		Archived:    true,
		IsFeatured:  true,
	}}}
	router := gin.New()
	RegisterAdminRoutes(router.Group("/admin/catalog"), NewAdminHandler(AdminUseCases{ListTitles: list}))
	request := httptest.NewRequest(http.MethodGet, "/admin/catalog/titles?q=Hidden&type=movie&include_archived=true&page=1&page_size=20", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{`"video_url":"https://media.example/master.m3u8"`, `"archived":true`, `"is_featured":true`, `"total_count":1`} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response missing %s: %s", expected, response.Body.String())
		}
	}
	if list.filter.Search == nil || *list.filter.Search != "Hidden" || list.filter.Type == nil || *list.filter.Type != domain.ContentTypeMovie || !list.includeArchived {
		t.Fatalf("unexpected filter passed to use case: %+v, include archived: %t", list.filter, list.includeArchived)
	}
}

func TestAdminTitleDetailReturnsStreamAndRelationships(t *testing.T) {
	gin.SetMode(gin.TestMode)
	streamURL := "https://media.example/master.m3u8"
	router := gin.New()
	RegisterAdminRoutes(router.Group("/admin/catalog"), NewAdminHandler(AdminUseCases{GetTitle: adminTitleGetStub{title: domain.Title{
		ID:          "title-id",
		Type:        domain.ContentTypeMovie,
		Title:       "Arrival",
		ReleaseDate: time.Date(2016, time.November, 11, 0, 0, 0, 0, time.UTC),
		VideoURL:    &streamURL,
		Genres:      []domain.Genre{{ID: "genre-id", Name: "Drama", Slug: "drama"}},
		Cast:        []domain.CastMember{{PersonID: "person-id", Name: "Actor", Role: "actor", BillingOrder: 1}},
	}}}))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/catalog/titles/title-id", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{`"video_url":"https://media.example/master.m3u8"`, `"genres":[`, `"cast":[`, `"name":"Drama"`} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("response missing %s: %s", expected, response.Body.String())
		}
	}
}
