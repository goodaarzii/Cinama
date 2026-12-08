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
	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type listTitlesStub struct {
	filter application.TitleFilter
	page   application.PageRequest
	calls  int
	titles []domain.Title
	err    error
}

type listFeaturedTitlesStub struct {
	limit  int32
	calls  int
	titles []domain.Title
	err    error
}

func (s *listFeaturedTitlesStub) Execute(_ context.Context, limit int32) ([]domain.Title, error) {
	s.calls++
	s.limit = limit
	return s.titles, s.err
}

func (s *listTitlesStub) Execute(
	_ context.Context,
	filter application.TitleFilter,
	page application.PageRequest,
) ([]domain.Title, application.PageMetadata, error) {
	s.calls++
	s.filter = filter
	s.page = page
	return s.titles, application.PageMetadata{Page: 2, PageSize: 5, TotalCount: 6, TotalPages: 2}, s.err
}

type getTitleStub struct {
	title domain.Title
	err   error
}

func (s getTitleStub) Execute(context.Context, string) (domain.Title, error) {
	return s.title, s.err
}

type listGenresStub struct{}

func (listGenresStub) Execute(context.Context) ([]domain.Genre, error) {
	return nil, nil
}

type listPeopleStub struct{}

func (listPeopleStub) Execute(
	context.Context,
	*string,
	application.PageRequest,
) ([]domain.Person, application.PageMetadata, error) {
	return nil, application.PageMetadata{}, nil
}

type getPersonStub struct{}

func (getPersonStub) Execute(context.Context, string) (domain.Person, error) {
	return domain.Person{}, nil
}

type personDetailStub struct {
	person domain.Person
}

func (s personDetailStub) Execute(context.Context, string) (domain.Person, error) {
	return s.person, nil
}

type listSeasonsStub struct{}

func (listSeasonsStub) Execute(context.Context, string) ([]domain.Season, error) {
	return nil, nil
}

type listEpisodesStub struct {
	episodes []domain.Episode
}

func (s listEpisodesStub) Execute(context.Context, string) ([]domain.Episode, error) {
	return s.episodes, nil
}

type createTitleStub struct {
	input application.CreateTitleInput
	title domain.Title
	err   error
	calls int
}

func (s *createTitleStub) Execute(_ context.Context, input application.CreateTitleInput) (domain.Title, error) {
	s.calls++
	s.input = input
	return s.title, s.err
}

func newTestHandler(listTitles ListTitlesUseCase, getTitle GetTitleUseCase) *Handler {
	return NewHandler(
		listTitles,
		getTitle,
		listGenresStub{},
		listPeopleStub{},
		getPersonStub{},
		listSeasonsStub{},
		listEpisodesStub{},
		&listFeaturedTitlesStub{},
	)
}

func newCreateTitleTestHandler(createTitle CreateTitleUseCase) *AdminHandler {
	return NewAdminHandler(AdminUseCases{CreateTitle: createTitle})
}

func TestListTitlesBindsFiltersAndReturnsPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)
	search := "Arrival"
	title := domain.Title{
		ID:          "title-1",
		Type:        domain.ContentTypeMovie,
		Title:       "Arrival",
		Description: "A science fiction film",
		ReleaseDate: time.Date(2016, time.November, 11, 0, 0, 0, 0, time.UTC),
		Genres:      []domain.Genre{{ID: "genre-1", Name: "Drama", Slug: "drama"}},
	}
	useCase := &listTitlesStub{titles: []domain.Title{title}}
	router := gin.New()
	RegisterRoutes(router.Group("/api/v1/catalog"), newTestHandler(useCase, getTitleStub{}))

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/catalog/titles?q=Arrival&type=MOVIE&year=2016&genre=drama&sort=title&order=asc&page=2&page_size=5",
		nil,
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if useCase.calls != 1 || useCase.filter.Search == nil || *useCase.filter.Search != search {
		t.Fatalf("search filter = %v, calls = %d, want %q and one call", useCase.filter.Search, useCase.calls, search)
	}
	if useCase.filter.Type == nil || *useCase.filter.Type != domain.ContentType("MOVIE") {
		t.Fatalf("content type filter = %v, want MOVIE passed to use case", useCase.filter.Type)
	}
	if useCase.filter.Year == nil || *useCase.filter.Year != 2016 || useCase.page.Page != 2 || useCase.page.PageSize != 5 {
		t.Fatalf("year or page values = (%v, %+v), want 2016 and page 2 size 5", useCase.filter.Year, useCase.page)
	}

	var result ListTitlesResponse
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Pagination.TotalCount != 6 || len(result.Titles) != 1 || result.Titles[0].ReleaseDate != "2016-11-11" {
		t.Fatalf("response = %+v, want one title, date and pagination", result)
	}
}

func TestListFeaturedTitlesBindsLimitAndOmitsStreamURL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	videoURL := "https://media.example/master.m3u8"
	featured := &listFeaturedTitlesStub{titles: []domain.Title{{
		ID:         "title-1",
		Title:      "Featured Film",
		IsFeatured: true,
		VideoURL:   &videoURL,
	}}}
	router := gin.New()
	handler := NewHandler(&listTitlesStub{}, getTitleStub{}, listGenresStub{}, listPeopleStub{}, getPersonStub{}, listSeasonsStub{}, listEpisodesStub{}, featured)
	RegisterRoutes(router.Group("/catalog"), handler)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/catalog/featured?limit=7", nil))

	if response.Code != http.StatusOK || featured.calls != 1 || featured.limit != 7 {
		t.Fatalf("status = %d, calls = %d, limit = %d, body = %s", response.Code, featured.calls, featured.limit, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"is_featured":true`) || strings.Contains(response.Body.String(), "video_url") {
		t.Fatalf("featured response should mark selected title and omit video URL: %s", response.Body.String())
	}
}

func TestListFeaturedTitlesRejectsInvalidLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	featured := &listFeaturedTitlesStub{}
	router := gin.New()
	RegisterRoutes(router.Group("/catalog"), NewHandler(&listTitlesStub{}, getTitleStub{}, listGenresStub{}, listPeopleStub{}, getPersonStub{}, listSeasonsStub{}, listEpisodesStub{}, featured))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/catalog/featured?limit=21", nil))

	if response.Code != http.StatusBadRequest || featured.calls != 0 {
		t.Fatalf("status = %d, calls = %d, body = %s", response.Code, featured.calls, response.Body.String())
	}
}

func TestListTitlesRejectsInvalidPageBeforeUseCase(t *testing.T) {
	gin.SetMode(gin.TestMode)
	useCase := &listTitlesStub{}
	router := gin.New()
	RegisterRoutes(router.Group("/catalog"), newTestHandler(useCase, getTitleStub{}))

	request := httptest.NewRequest(http.MethodGet, "/catalog/titles?page_size=0", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if useCase.calls != 0 {
		t.Fatal("list titles use case was called with invalid pagination")
	}
}

func TestGetTitleMapsMissingTitleToNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterRoutes(router.Group("/catalog"), newTestHandler(
		&listTitlesStub{},
		getTitleStub{err: domain.ErrTitleNotFound},
	))

	request := httptest.NewRequest(http.MethodGet, "/catalog/titles/missing", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestGetTitleDoesNotExposeVideoURL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	videoURL := "https://media.example.com/movie/master.m3u8"
	router := gin.New()
	RegisterRoutes(router.Group("/catalog"), newTestHandler(
		&listTitlesStub{},
		getTitleStub{title: domain.Title{ID: "title-1", VideoURL: &videoURL}},
	))
	request := httptest.NewRequest(http.MethodGet, "/catalog/titles/title-1", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	var result map[string]any
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if _, exists := result["video_url"]; exists {
		t.Fatalf("public title response exposed video_url: %s", response.Body.String())
	}
}

func TestGetTitleReturnsCanonicalPrimaryImageURLs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	posterURL := "https://images.example/poster.jpg"
	backdropURL := "https://images.example/backdrop.jpg"
	router := gin.New()
	RegisterRoutes(router.Group("/catalog"), newTestHandler(
		&listTitlesStub{},
		getTitleStub{title: domain.Title{ID: "title-1", PosterURL: &posterURL, BackdropURL: &backdropURL}},
	))
	request := httptest.NewRequest(http.MethodGet, "/catalog/titles/title-1", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	var result TitleResponse
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if result.PosterURL == nil || *result.PosterURL != posterURL || result.BackdropURL == nil || *result.BackdropURL != backdropURL {
		t.Fatalf("primary image URL response = %+v", result)
	}
}

func TestGetPersonReturnsImageAndCatalogCredits(t *testing.T) {
	gin.SetMode(gin.TestMode)
	portraitURL := "https://images.example/person.jpg"
	person := domain.Person{
		ID:              "person-1",
		Name:            "Tom Cruise",
		ProfileImageURL: &portraitURL,
		Credits: []domain.PersonCredit{
			{Title: domain.Title{ID: "movie-1", Type: domain.ContentTypeMovie, Title: "Movie"}, Role: "actor"},
			{Title: domain.Title{ID: "series-1", Type: domain.ContentTypeSeries, Title: "Series"}, Role: "producer"},
		},
	}
	handler := NewHandler(&listTitlesStub{}, getTitleStub{}, listGenresStub{}, listPeopleStub{}, personDetailStub{person: person}, listSeasonsStub{}, listEpisodesStub{}, &listFeaturedTitlesStub{})
	router := gin.New()
	RegisterRoutes(router.Group("/catalog"), handler)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/catalog/people/person-1", nil))

	var result PersonResponse
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if result.ProfileImageURL == nil || *result.ProfileImageURL != portraitURL || len(result.Credits) != 2 {
		t.Fatalf("person response = %+v, want portrait and two credits", result)
	}
	if result.Credits[0].Title.Type != "movie" || result.Credits[1].Title.Type != "series" {
		t.Fatalf("person credit content types = (%q, %q), want movie and series", result.Credits[0].Title.Type, result.Credits[1].Title.Type)
	}
}

func TestListEpisodesDoesNotExposeVideoURL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	videoURL := "https://media.example.com/series/episode-1/master.m3u8"
	episodes := listEpisodesStub{episodes: []domain.Episode{{ID: "episode-1", VideoURL: &videoURL}}}
	handler := NewHandler(
		&listTitlesStub{},
		getTitleStub{},
		listGenresStub{},
		listPeopleStub{},
		getPersonStub{},
		listSeasonsStub{},
		episodes,
		&listFeaturedTitlesStub{},
	)
	router := gin.New()
	RegisterRoutes(router.Group("/catalog"), handler)
	request := httptest.NewRequest(http.MethodGet, "/catalog/seasons/season-1/episodes", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	var result map[string]any
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	items, ok := result["episodes"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("unexpected episodes response: %+v", result)
	}
	if _, exists := items[0].(map[string]any)["video_url"]; exists {
		t.Fatalf("public episode response exposed video_url: %s", response.Body.String())
	}
}

func TestCreateTitleReturnsCreatedResource(t *testing.T) {
	gin.SetMode(gin.TestMode)
	videoURL := "https://media.example.com/movie/master.m3u8"
	useCase := &createTitleStub{title: domain.Title{
		ID:          "title-1",
		Type:        domain.ContentTypeMovie,
		Title:       "Arrival",
		ReleaseDate: time.Date(2016, time.November, 11, 0, 0, 0, 0, time.UTC),
		VideoURL:    &videoURL,
	}}
	router := gin.New()
	RegisterAdminRoutes(router.Group("/admin/catalog"), newCreateTitleTestHandler(useCase))
	request := httptest.NewRequest(http.MethodPost, "/admin/catalog/titles", strings.NewReader(
		`{"type":"movie","title":"Arrival","release_date":"2016-11-11","video_url":"https://media.example.com/movie/master.m3u8"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if useCase.calls != 1 || useCase.input.ReleaseDate.Format("2006-01-02") != "2016-11-11" ||
		useCase.input.VideoURL == nil || *useCase.input.VideoURL != videoURL {
		t.Fatalf("create title input = %+v, calls = %d", useCase.input, useCase.calls)
	}
	var result TitleResponse
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.ID != "title-1" {
		t.Fatalf("created title response = %+v, error = %v", result, err)
	}
	if strings.Contains(response.Body.String(), "video_url") {
		t.Fatalf("catalog response exposed video_url: %s", response.Body.String())
	}
}

func TestCreateTitleRejectsInvalidDateBeforeUseCase(t *testing.T) {
	gin.SetMode(gin.TestMode)
	useCase := &createTitleStub{}
	router := gin.New()
	RegisterAdminRoutes(router.Group("/admin/catalog"), newCreateTitleTestHandler(useCase))
	request := httptest.NewRequest(http.MethodPost, "/admin/catalog/titles", strings.NewReader(
		`{"type":"movie","title":"Arrival","release_date":"11-11-2016"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if useCase.calls != 0 {
		t.Fatal("create title use case was called with an invalid date")
	}
}
