package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type createCatalogStub struct {
	titleInput   CreateTitleInput
	genreInput   CreateGenreInput
	personInput  CreatePersonInput
	title        domain.Title
	season       domain.Season
	episode      domain.Episode
	episodeInput CreateEpisodeInput
	err          error
	calls        int
}

func (s *createCatalogStub) CreateTitle(_ context.Context, input CreateTitleInput) (domain.Title, error) {
	s.calls++
	s.titleInput = input
	return s.title, s.err
}

func (s *createCatalogStub) CreateGenre(_ context.Context, input CreateGenreInput) (domain.Genre, error) {
	s.calls++
	s.genreInput = input
	return domain.Genre{}, s.err
}

func (s *createCatalogStub) CreatePerson(_ context.Context, input CreatePersonInput) (domain.Person, error) {
	s.calls++
	s.personInput = input
	return domain.Person{}, s.err
}

func (s *createCatalogStub) CreateSeason(context.Context, string, CreateSeasonInput) (domain.Season, error) {
	s.calls++
	return s.season, s.err
}

func (s *createCatalogStub) CreateEpisode(_ context.Context, _ string, input CreateEpisodeInput) (domain.Episode, error) {
	s.calls++
	s.episodeInput = input
	return s.episode, s.err
}

type titleReaderStub struct {
	title domain.Title
	err   error
	calls int
}

func (s *titleReaderStub) GetTitleByID(context.Context, string) (domain.Title, error) {
	s.calls++
	return s.title, s.err
}

type seasonReaderStub struct {
	season domain.Season
	title  domain.Title
	err    error
}

func (s seasonReaderStub) GetSeasonByID(context.Context, string) (domain.Season, error) {
	return s.season, s.err
}

func (s seasonReaderStub) GetTitleByID(context.Context, string) (domain.Title, error) {
	return s.title, s.err
}

func TestCreateTitleNormalizesAndValidatesRelationships(t *testing.T) {
	repository := &createCatalogStub{}
	useCase := NewCreateTitleUseCase(repository)
	posterURL := " https://example.com/poster.jpg "
	videoURL := " https://example.com/movie/master.m3u8 "
	rating := " PG-13 "
	input := CreateTitleInput{
		Type:           " MOVIE ",
		Title:          "  Arrival  ",
		ReleaseDate:    time.Date(2016, time.November, 11, 0, 0, 0, 0, time.UTC),
		PosterURL:      &posterURL,
		VideoURL:       &videoURL,
		MaturityRating: &rating,
		GenreIDs:       []string{"genre-id"},
		Cast:           []CreateCastInput{{PersonID: "person-id", BillingOrder: 2}},
	}

	if _, err := useCase.Execute(context.Background(), input); err != nil {
		t.Fatalf("CreateTitle returned an error: %v", err)
	}
	if repository.calls != 1 || repository.titleInput.Type != domain.ContentTypeMovie || repository.titleInput.Title != "Arrival" {
		t.Fatalf("normalized title input = %+v, calls = %d", repository.titleInput, repository.calls)
	}
	if repository.titleInput.PosterURL == nil || *repository.titleInput.PosterURL != "https://example.com/poster.jpg" {
		t.Fatalf("normalized poster URL = %v", repository.titleInput.PosterURL)
	}
	if repository.titleInput.VideoURL == nil || *repository.titleInput.VideoURL != "https://example.com/movie/master.m3u8" {
		t.Fatalf("normalized video URL = %v", repository.titleInput.VideoURL)
	}
	if repository.titleInput.Cast[0].Role != "cast" {
		t.Fatalf("default cast role = %q, want cast", repository.titleInput.Cast[0].Role)
	}
}

func TestCreateTitleRejectsInvalidInputBeforeRepository(t *testing.T) {
	repository := &createCatalogStub{}
	useCase := NewCreateTitleUseCase(repository)
	tests := []struct {
		name  string
		input CreateTitleInput
	}{
		{name: "unsupported type", input: CreateTitleInput{Type: "documentary", Title: "Film", ReleaseDate: time.Now()}},
		{name: "missing release date", input: CreateTitleInput{Type: domain.ContentTypeMovie, Title: "Film"}},
		{name: "invalid URL", input: CreateTitleInput{Type: domain.ContentTypeMovie, Title: "Film", ReleaseDate: time.Now(), PosterURL: stringPointer("file://poster.jpg")}},
		{name: "invalid video URL", input: CreateTitleInput{Type: domain.ContentTypeMovie, Title: "Film", ReleaseDate: time.Now(), VideoURL: stringPointer("file://movie.m3u8")}},
		{name: "series cannot have a direct video URL", input: CreateTitleInput{Type: domain.ContentTypeSeries, Title: "Series", ReleaseDate: time.Now(), VideoURL: stringPointer("https://example.com/series.m3u8")}},
		{name: "duplicate genres", input: CreateTitleInput{Type: domain.ContentTypeMovie, Title: "Film", ReleaseDate: time.Now(), GenreIDs: []string{"same", "same"}}},
		{name: "negative runtime", input: CreateTitleInput{Type: domain.ContentTypeMovie, Title: "Film", ReleaseDate: time.Now(), RuntimeMinutes: intPointer(-1)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := useCase.Execute(context.Background(), test.input)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("error = %v, want %v", err, domain.ErrInvalidInput)
			}
		})
	}
	if repository.calls != 0 {
		t.Fatalf("repository calls = %d, want 0 for invalid inputs", repository.calls)
	}
}

func TestCreateSeasonRequiresSeries(t *testing.T) {
	repository := &createCatalogStub{}
	titles := &titleReaderStub{title: domain.Title{Type: domain.ContentTypeMovie}}
	useCase := NewCreateSeasonUseCase(repository, titles)

	_, err := useCase.Execute(context.Background(), "title-id", CreateSeasonInput{SeasonNumber: 1, Name: "Season 1"})
	if !errors.Is(err, domain.ErrNotSeries) {
		t.Fatalf("error = %v, want %v", err, domain.ErrNotSeries)
	}
	if repository.calls != 0 {
		t.Fatal("repository created a season for a movie")
	}
}

func TestCreateEpisodeRequiresSeriesParent(t *testing.T) {
	repository := &createCatalogStub{}
	seasons := seasonReaderStub{
		season: domain.Season{TitleID: "movie-id"},
		title:  domain.Title{Type: domain.ContentTypeMovie},
	}
	useCase := NewCreateEpisodeUseCase(repository, seasons)

	_, err := useCase.Execute(context.Background(), "season-id", CreateEpisodeInput{EpisodeNumber: 1, Title: "Episode"})
	if !errors.Is(err, domain.ErrNotSeries) {
		t.Fatalf("error = %v, want %v", err, domain.ErrNotSeries)
	}
	if repository.calls != 0 {
		t.Fatal("repository created an episode for a movie")
	}
}

func TestCreateEpisodeNormalizesVideoURL(t *testing.T) {
	repository := &createCatalogStub{}
	seasons := seasonReaderStub{
		season: domain.Season{TitleID: "series-id"},
		title:  domain.Title{Type: domain.ContentTypeSeries},
	}
	useCase := NewCreateEpisodeUseCase(repository, seasons)
	videoURL := " https://example.com/episode/master.m3u8 "

	if _, err := useCase.Execute(context.Background(), "season-id", CreateEpisodeInput{
		EpisodeNumber: 1,
		Title:         "Pilot",
		VideoURL:      &videoURL,
	}); err != nil {
		t.Fatalf("CreateEpisode returned an error: %v", err)
	}
	if repository.episodeInput.VideoURL == nil || *repository.episodeInput.VideoURL != "https://example.com/episode/master.m3u8" {
		t.Fatalf("normalized episode video URL = %v", repository.episodeInput.VideoURL)
	}
}

func stringPointer(value string) *string { return &value }

func intPointer(value int32) *int32 { return &value }
