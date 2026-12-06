package application

import (
	"context"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type CreateTitleInput struct {
	Type           domain.ContentType
	Title          string
	Description    string
	ReleaseDate    time.Time
	RuntimeMinutes *int32
	MaturityRating *string
	PosterURL      *string
	BackdropURL    *string
	VideoURL       *string
	GenreIDs       []string
	Cast           []CreateCastInput
}

type CreateCastInput struct {
	PersonID      string
	Role          string
	CharacterName *string
	BillingOrder  int32
}

type CreateGenreInput struct {
	Name string
	Slug string
}

type CreatePersonInput struct {
	Name            string
	Biography       string
	ProfileImageURL *string
}

type CreateSeasonInput struct {
	SeasonNumber int32
	Name         string
	ReleaseDate  *time.Time
}

type CreateEpisodeInput struct {
	EpisodeNumber  int32
	Title          string
	Description    string
	ReleaseDate    *time.Time
	RuntimeMinutes *int32
	VideoURL       *string
}

type CatalogWriter interface {
	CreateTitle(context.Context, CreateTitleInput) (domain.Title, error)
	CreateGenre(context.Context, CreateGenreInput) (domain.Genre, error)
	CreatePerson(context.Context, CreatePersonInput) (domain.Person, error)
	CreateSeason(context.Context, string, CreateSeasonInput) (domain.Season, error)
	CreateEpisode(context.Context, string, CreateEpisodeInput) (domain.Episode, error)
}

type TitleReader interface {
	GetTitleByID(context.Context, string) (domain.Title, error)
}

type SeasonReader interface {
	GetSeasonByID(context.Context, string) (domain.Season, error)
	GetTitleByID(context.Context, string) (domain.Title, error)
}

type CreateTitleUseCase struct {
	catalog CatalogWriter
}

func NewCreateTitleUseCase(catalog CatalogWriter) *CreateTitleUseCase {
	return &CreateTitleUseCase{catalog: catalog}
}

func (uc *CreateTitleUseCase) Execute(ctx context.Context, input CreateTitleInput) (domain.Title, error) {
	normalized, err := normalizeCreateTitle(input)
	if err != nil {
		return domain.Title{}, err
	}
	return uc.catalog.CreateTitle(ctx, normalized)
}

type CreateGenreUseCase struct {
	catalog CatalogWriter
}

func NewCreateGenreUseCase(catalog CatalogWriter) *CreateGenreUseCase {
	return &CreateGenreUseCase{catalog: catalog}
}

func (uc *CreateGenreUseCase) Execute(ctx context.Context, input CreateGenreInput) (domain.Genre, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	if !validText(input.Name, 80) || !validSlug(input.Slug) {
		return domain.Genre{}, domain.ErrInvalidInput
	}
	return uc.catalog.CreateGenre(ctx, input)
}

type CreatePersonUseCase struct {
	catalog CatalogWriter
}

func NewCreatePersonUseCase(catalog CatalogWriter) *CreatePersonUseCase {
	return &CreatePersonUseCase{catalog: catalog}
}

func (uc *CreatePersonUseCase) Execute(ctx context.Context, input CreatePersonInput) (domain.Person, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Biography = strings.TrimSpace(input.Biography)
	input.ProfileImageURL, _ = normalizeURL(input.ProfileImageURL)
	if !validText(input.Name, 255) || !utf8.ValidString(input.Biography) || !validOptionalURL(input.ProfileImageURL) {
		return domain.Person{}, domain.ErrInvalidInput
	}
	return uc.catalog.CreatePerson(ctx, input)
}

type CreateSeasonUseCase struct {
	catalog CatalogWriter
	titles  TitleReader
}

func NewCreateSeasonUseCase(catalog CatalogWriter, titles TitleReader) *CreateSeasonUseCase {
	return &CreateSeasonUseCase{catalog: catalog, titles: titles}
}

func (uc *CreateSeasonUseCase) Execute(
	ctx context.Context,
	titleID string,
	input CreateSeasonInput,
) (domain.Season, error) {
	title, err := uc.titles.GetTitleByID(ctx, titleID)
	if err != nil {
		return domain.Season{}, err
	}
	if title.Type != domain.ContentTypeSeries {
		return domain.Season{}, domain.ErrNotSeries
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.SeasonNumber < 1 || !validText(input.Name, 255) || !validOptionalDate(input.ReleaseDate) {
		return domain.Season{}, domain.ErrInvalidInput
	}
	return uc.catalog.CreateSeason(ctx, titleID, input)
}

type CreateEpisodeUseCase struct {
	catalog CatalogWriter
	seasons SeasonReader
}

func NewCreateEpisodeUseCase(catalog CatalogWriter, seasons SeasonReader) *CreateEpisodeUseCase {
	return &CreateEpisodeUseCase{catalog: catalog, seasons: seasons}
}

func (uc *CreateEpisodeUseCase) Execute(
	ctx context.Context,
	seasonID string,
	input CreateEpisodeInput,
) (domain.Episode, error) {
	season, err := uc.seasons.GetSeasonByID(ctx, seasonID)
	if err != nil {
		return domain.Episode{}, err
	}
	title, err := uc.seasons.GetTitleByID(ctx, season.TitleID)
	if err != nil {
		return domain.Episode{}, err
	}
	if title.Type != domain.ContentTypeSeries {
		return domain.Episode{}, domain.ErrNotSeries
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.VideoURL, _ = normalizeURL(input.VideoURL)
	if input.EpisodeNumber < 1 || !validText(input.Title, 255) || !utf8.ValidString(input.Description) ||
		!validOptionalDate(input.ReleaseDate) || !validRuntime(input.RuntimeMinutes) || !validOptionalURL(input.VideoURL) {
		return domain.Episode{}, domain.ErrInvalidInput
	}
	return uc.catalog.CreateEpisode(ctx, seasonID, input)
}

func normalizeCreateTitle(input CreateTitleInput) (CreateTitleInput, error) {
	input.Type = domain.ContentType(strings.ToLower(strings.TrimSpace(string(input.Type))))
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.MaturityRating = normalizeOptionalText(input.MaturityRating)
	input.PosterURL, _ = normalizeURL(input.PosterURL)
	input.BackdropURL, _ = normalizeURL(input.BackdropURL)
	input.VideoURL, _ = normalizeURL(input.VideoURL)
	if (input.Type != domain.ContentTypeMovie && input.Type != domain.ContentTypeSeries) ||
		!validText(input.Title, 255) || !utf8.ValidString(input.Description) || input.ReleaseDate.IsZero() ||
		!validRuntime(input.RuntimeMinutes) || !validTextPointer(input.MaturityRating, 20) ||
		!validOptionalURL(input.PosterURL) || !validOptionalURL(input.BackdropURL) || !validOptionalURL(input.VideoURL) ||
		(input.Type == domain.ContentTypeSeries && input.VideoURL != nil) ||
		len(input.GenreIDs) > 50 || len(input.Cast) > 100 {
		return CreateTitleInput{}, domain.ErrInvalidInput
	}
	seenGenres := make(map[string]struct{}, len(input.GenreIDs))
	for index, id := range input.GenreIDs {
		id = strings.ToLower(strings.TrimSpace(id))
		if id == "" {
			return CreateTitleInput{}, domain.ErrInvalidInput
		}
		if _, exists := seenGenres[id]; exists {
			return CreateTitleInput{}, domain.ErrInvalidInput
		}
		seenGenres[id] = struct{}{}
		input.GenreIDs[index] = id
	}
	for index := range input.Cast {
		member := &input.Cast[index]
		member.PersonID = strings.TrimSpace(member.PersonID)
		member.Role = strings.TrimSpace(member.Role)
		if member.Role == "" {
			member.Role = "cast"
		}
		member.CharacterName = normalizeOptionalText(member.CharacterName)
		if member.PersonID == "" || !validText(member.Role, 32) || !validTextPointer(member.CharacterName, 255) || member.BillingOrder < 0 {
			return CreateTitleInput{}, domain.ErrInvalidInput
		}
	}
	return input, nil
}

func validRuntime(runtime *int32) bool {
	return runtime == nil || *runtime > 0
}

func validOptionalDate(date *time.Time) bool {
	return date == nil || !date.IsZero()
}

func validText(value string, maxLength int) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) > 0 && utf8.RuneCountInString(value) <= maxLength
}

func validTextPointer(value *string, maxLength int) bool {
	return value == nil || validText(*value, maxLength)
}

func normalizeOptionalText(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeURL(value *string) (*string, error) {
	value = normalizeOptionalText(value)
	if value == nil {
		return nil, nil
	}
	parsed, err := url.Parse(*value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return value, domain.ErrInvalidInput
	}
	return value, nil
}

func validOptionalURL(value *string) bool {
	_, err := normalizeURL(value)
	return err == nil
}
