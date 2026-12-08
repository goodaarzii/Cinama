package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type CatalogRepository interface {
	ListTitles(ctx context.Context, filter TitleFilter, page PageRequest) ([]domain.Title, int64, error)
	GetTitleByID(ctx context.Context, titleID string) (domain.Title, error)
	ListGenres(ctx context.Context) ([]domain.Genre, error)
	ListGenresByTitleID(ctx context.Context, titleID string) ([]domain.Genre, error)
	ListCastByTitleID(ctx context.Context, titleID string) ([]domain.CastMember, error)
	ListPeople(ctx context.Context, search *string, page PageRequest) ([]domain.Person, int64, error)
	GetPersonByID(ctx context.Context, personID string) (domain.Person, error)
	ListPersonCredits(ctx context.Context, personID string) ([]domain.PersonCredit, error)
	ListSeasonsByTitleID(ctx context.Context, titleID string) ([]domain.Season, error)
	GetSeasonByID(ctx context.Context, seasonID string) (domain.Season, error)
	ListEpisodesBySeasonID(ctx context.Context, seasonID string) ([]domain.Episode, error)
}
