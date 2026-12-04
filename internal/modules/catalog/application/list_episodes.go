package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type ListEpisodesUseCase struct {
	catalog CatalogRepository
}

func NewListEpisodesUseCase(catalog CatalogRepository) *ListEpisodesUseCase {
	return &ListEpisodesUseCase{catalog: catalog}
}

func (uc *ListEpisodesUseCase) Execute(ctx context.Context, seasonID string) ([]domain.Episode, error) {
	season, err := uc.catalog.GetSeasonByID(ctx, seasonID)
	if err != nil {
		return nil, err
	}
	title, err := uc.catalog.GetTitleByID(ctx, season.TitleID)
	if err != nil {
		return nil, err
	}
	if title.Type != domain.ContentTypeSeries {
		return nil, domain.ErrNotSeries
	}
	return uc.catalog.ListEpisodesBySeasonID(ctx, seasonID)
}
