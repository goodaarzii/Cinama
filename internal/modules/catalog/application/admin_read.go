package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type AdminCatalogReadRepository interface {
	ListAdminTitles(context.Context, TitleFilter, PageRequest, bool) ([]domain.Title, int64, error)
	GetAdminTitleByID(context.Context, string) (domain.Title, error)
	ListGenresByTitleID(context.Context, string) ([]domain.Genre, error)
	ListCastByTitleID(context.Context, string) ([]domain.CastMember, error)
	ListAdminSeasonsByTitleID(context.Context, string, bool) ([]domain.Season, error)
	GetAdminSeasonByID(context.Context, string) (domain.Season, error)
	ListAdminEpisodesBySeasonID(context.Context, string, bool) ([]domain.Episode, error)
}

type ListAdminTitlesUseCase struct {
	catalog AdminCatalogReadRepository
}

func NewListAdminTitlesUseCase(catalog AdminCatalogReadRepository) *ListAdminTitlesUseCase {
	return &ListAdminTitlesUseCase{catalog: catalog}
}

func (uc *ListAdminTitlesUseCase) Execute(
	ctx context.Context,
	filter TitleFilter,
	page PageRequest,
	includeArchived bool,
) ([]domain.Title, PageMetadata, error) {
	page, _, err := normalizePage(page)
	if err != nil {
		return nil, PageMetadata{}, err
	}
	filter, err = normalizeTitleFilter(filter)
	if err != nil {
		return nil, PageMetadata{}, err
	}
	titles, totalCount, err := uc.catalog.ListAdminTitles(ctx, filter, page, includeArchived)
	if err != nil {
		return nil, PageMetadata{}, err
	}
	return titles, pageMetadata(page, totalCount), nil
}

type GetAdminTitleUseCase struct {
	catalog AdminCatalogReadRepository
}

func NewGetAdminTitleUseCase(catalog AdminCatalogReadRepository) *GetAdminTitleUseCase {
	return &GetAdminTitleUseCase{catalog: catalog}
}

func (uc *GetAdminTitleUseCase) Execute(ctx context.Context, titleID string) (domain.Title, error) {
	title, err := uc.catalog.GetAdminTitleByID(ctx, titleID)
	if err != nil {
		return domain.Title{}, err
	}
	title.Genres, err = uc.catalog.ListGenresByTitleID(ctx, titleID)
	if err != nil {
		return domain.Title{}, err
	}
	title.Cast, err = uc.catalog.ListCastByTitleID(ctx, titleID)
	if err != nil {
		return domain.Title{}, err
	}
	return title, nil
}

type ListAdminSeasonsUseCase struct {
	catalog AdminCatalogReadRepository
}

func NewListAdminSeasonsUseCase(catalog AdminCatalogReadRepository) *ListAdminSeasonsUseCase {
	return &ListAdminSeasonsUseCase{catalog: catalog}
}

func (uc *ListAdminSeasonsUseCase) Execute(ctx context.Context, titleID string, includeArchived bool) ([]domain.Season, error) {
	title, err := uc.catalog.GetAdminTitleByID(ctx, titleID)
	if err != nil {
		return nil, err
	}
	if title.Type != domain.ContentTypeSeries {
		return nil, domain.ErrNotSeries
	}
	return uc.catalog.ListAdminSeasonsByTitleID(ctx, titleID, includeArchived)
}

type ListAdminEpisodesUseCase struct {
	catalog AdminCatalogReadRepository
}

func NewListAdminEpisodesUseCase(catalog AdminCatalogReadRepository) *ListAdminEpisodesUseCase {
	return &ListAdminEpisodesUseCase{catalog: catalog}
}

func (uc *ListAdminEpisodesUseCase) Execute(ctx context.Context, seasonID string, includeArchived bool) ([]domain.Episode, error) {
	season, err := uc.catalog.GetAdminSeasonByID(ctx, seasonID)
	if err != nil {
		return nil, err
	}
	title, err := uc.catalog.GetAdminTitleByID(ctx, season.TitleID)
	if err != nil {
		return nil, err
	}
	if title.Type != domain.ContentTypeSeries {
		return nil, domain.ErrNotSeries
	}
	return uc.catalog.ListAdminEpisodesBySeasonID(ctx, seasonID, includeArchived)
}
