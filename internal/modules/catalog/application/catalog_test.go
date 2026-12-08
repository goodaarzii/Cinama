package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type catalogTestRepository struct {
	titleFilter     TitleFilter
	titlePage       PageRequest
	peopleSearch    *string
	peoplePage      PageRequest
	titleCalls      int
	peopleCalls     int
	seasonListCalls int
	titles          []domain.Title
	totalCount      int64
	seasonTitle     domain.Title
	season          domain.Season
	person          domain.Person
	personCredits   []domain.PersonCredit
	personCreditErr error
}

func (r *catalogTestRepository) ListTitles(
	_ context.Context,
	filter TitleFilter,
	page PageRequest,
) ([]domain.Title, int64, error) {
	r.titleCalls++
	r.titleFilter = filter
	r.titlePage = page
	return r.titles, r.totalCount, nil
}

func (r *catalogTestRepository) GetTitleByID(context.Context, string) (domain.Title, error) {
	return r.seasonTitle, nil
}

func (r *catalogTestRepository) ListGenres(context.Context) ([]domain.Genre, error) {
	return nil, nil
}

func (r *catalogTestRepository) ListGenresByTitleID(context.Context, string) ([]domain.Genre, error) {
	return nil, nil
}

func (r *catalogTestRepository) ListCastByTitleID(context.Context, string) ([]domain.CastMember, error) {
	return nil, nil
}

func (r *catalogTestRepository) ListPeople(
	_ context.Context,
	search *string,
	page PageRequest,
) ([]domain.Person, int64, error) {
	r.peopleCalls++
	r.peopleSearch = search
	r.peoplePage = page
	return nil, r.totalCount, nil
}

func (r *catalogTestRepository) GetPersonByID(context.Context, string) (domain.Person, error) {
	return r.person, nil
}

func (r *catalogTestRepository) ListPersonCredits(context.Context, string) ([]domain.PersonCredit, error) {
	return r.personCredits, r.personCreditErr
}

func (r *catalogTestRepository) ListSeasonsByTitleID(context.Context, string) ([]domain.Season, error) {
	r.seasonListCalls++
	return nil, nil
}

func (r *catalogTestRepository) GetSeasonByID(context.Context, string) (domain.Season, error) {
	return r.season, nil
}

func (r *catalogTestRepository) ListEpisodesBySeasonID(context.Context, string) ([]domain.Episode, error) {
	return nil, nil
}

func TestListTitlesNormalizesFiltersAndPagination(t *testing.T) {
	repository := &catalogTestRepository{totalCount: 21}
	useCase := NewListTitlesUseCase(repository)
	search := "  Arrival  "
	contentType := domain.ContentType(" MOVIE ")
	year := int32(2016)
	genre := " Science-Fiction "

	titles, pagination, err := useCase.Execute(context.Background(), TitleFilter{
		Search:    &search,
		Type:      &contentType,
		Year:      &year,
		Genre:     &genre,
		SortBy:    " TITLE ",
		SortOrder: " ASC ",
	}, PageRequest{Page: 2, PageSize: 10})
	if err != nil {
		t.Fatalf("ListTitles returned an error: %v", err)
	}
	if len(titles) != 0 {
		t.Fatalf("titles count = %d, want 0", len(titles))
	}
	if repository.titleFilter.Search == nil || *repository.titleFilter.Search != "Arrival" {
		t.Fatalf("normalized search = %v, want Arrival", repository.titleFilter.Search)
	}
	if repository.titleFilter.Type == nil || *repository.titleFilter.Type != domain.ContentTypeMovie {
		t.Fatalf("normalized type = %v, want movie", repository.titleFilter.Type)
	}
	if repository.titleFilter.Genre == nil || *repository.titleFilter.Genre != "science-fiction" {
		t.Fatalf("normalized genre = %v, want science-fiction", repository.titleFilter.Genre)
	}
	if repository.titleFilter.SortBy != "title" || repository.titleFilter.SortOrder != "asc" {
		t.Fatalf("sort = (%q, %q), want (title, asc)", repository.titleFilter.SortBy, repository.titleFilter.SortOrder)
	}
	if repository.titlePage.Page != 2 || repository.titlePage.PageSize != 10 || repository.titlePage.Offset != 10 {
		t.Fatalf("repository page = %+v, want page 2, size 10, offset 10", repository.titlePage)
	}
	if pagination.Page != 2 || pagination.PageSize != 10 || pagination.TotalCount != 21 || pagination.TotalPages != 3 {
		t.Fatalf("pagination = %+v, want page 2, size 10, total 21, pages 3", pagination)
	}
}

func TestListTitlesAcceptsCreatedAtSort(t *testing.T) {
	repository := &catalogTestRepository{}
	useCase := NewListTitlesUseCase(repository)

	_, _, err := useCase.Execute(context.Background(), TitleFilter{SortBy: " CREATED_AT ", SortOrder: "ASC"}, PageRequest{})
	if err != nil {
		t.Fatalf("ListTitles returned an error: %v", err)
	}
	if repository.titleFilter.SortBy != "created_at" || repository.titleFilter.SortOrder != "asc" {
		t.Fatalf("sort = (%q, %q), want (created_at, asc)", repository.titleFilter.SortBy, repository.titleFilter.SortOrder)
	}
}

func TestListTitlesRejectsInvalidFiltersBeforeRepository(t *testing.T) {
	invalidType := domain.ContentType("film")
	invalidYear := int32(1800)
	invalidGenre := "not_a_slug"
	longSearch := strings.Repeat("a", 101)

	tests := []struct {
		name   string
		filter TitleFilter
		page   PageRequest
	}{
		{name: "content type", filter: TitleFilter{Type: &invalidType}},
		{name: "year", filter: TitleFilter{Year: &invalidYear}},
		{name: "genre slug", filter: TitleFilter{Genre: &invalidGenre}},
		{name: "search length", filter: TitleFilter{Search: &longSearch}},
		{name: "sort key", filter: TitleFilter{SortBy: "rating"}},
		{name: "page size", page: PageRequest{Page: 1, PageSize: 101}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &catalogTestRepository{}
			useCase := NewListTitlesUseCase(repository)

			_, _, err := useCase.Execute(context.Background(), test.filter, test.page)
			if !errors.Is(err, domain.ErrInvalidFilter) {
				t.Fatalf("ListTitles error = %v, want %v", err, domain.ErrInvalidFilter)
			}
			if repository.titleCalls != 0 {
				t.Fatal("repository was called with an invalid filter")
			}
		})
	}
}

func TestListPeopleDefaultsPaginationAndIgnoresBlankSearch(t *testing.T) {
	repository := &catalogTestRepository{totalCount: 1}
	useCase := NewListPeopleUseCase(repository)
	search := "   "

	_, pagination, err := useCase.Execute(context.Background(), &search, PageRequest{})
	if err != nil {
		t.Fatalf("ListPeople returned an error: %v", err)
	}
	if repository.peopleSearch != nil {
		t.Fatalf("normalized search = %q, want nil", *repository.peopleSearch)
	}
	if repository.peoplePage.Page != 1 || repository.peoplePage.PageSize != DefaultPageSize || repository.peoplePage.Offset != 0 {
		t.Fatalf("repository page = %+v, want page 1, default size, offset 0", repository.peoplePage)
	}
	if pagination.TotalCount != 1 || pagination.TotalPages != 1 {
		t.Fatalf("pagination = %+v, want one result on one page", pagination)
	}
}

func TestGetPersonIncludesItsCatalogCredits(t *testing.T) {
	credits := []domain.PersonCredit{{Title: domain.Title{ID: "title-1", Title: "Arrival"}, Role: "actor"}}
	repository := &catalogTestRepository{person: domain.Person{ID: "person-1", Name: "Amy Adams"}, personCredits: credits}
	person, err := NewGetPersonUseCase(repository).Execute(context.Background(), "person-1")
	if err != nil {
		t.Fatalf("GetPerson returned an error: %v", err)
	}
	if len(person.Credits) != 1 || person.Credits[0].Title.Title != "Arrival" || person.Credits[0].Role != "actor" {
		t.Fatalf("person credits = %+v, want the linked title and role", person.Credits)
	}
}

func TestListSeasonsRejectsMovies(t *testing.T) {
	repository := &catalogTestRepository{
		seasonTitle: domain.Title{Type: domain.ContentTypeMovie},
	}
	useCase := NewListSeasonsUseCase(repository)

	_, err := useCase.Execute(context.Background(), "title-id")
	if !errors.Is(err, domain.ErrNotSeries) {
		t.Fatalf("ListSeasons error = %v, want %v", err, domain.ErrNotSeries)
	}
	if repository.seasonListCalls != 0 {
		t.Fatal("seasons were loaded for a movie")
	}
}
