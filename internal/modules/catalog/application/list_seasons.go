package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type ListSeasonsUseCase struct {
	catalog CatalogRepository
}

func NewListSeasonsUseCase(catalog CatalogRepository) *ListSeasonsUseCase {
	return &ListSeasonsUseCase{catalog: catalog}
}

func (uc *ListSeasonsUseCase) Execute(ctx context.Context, titleID string) ([]domain.Season, error) {
	title, err := uc.catalog.GetTitleByID(ctx, titleID)
	if err != nil {
		return nil, err
	}
	if title.Type != domain.ContentTypeSeries {
		return nil, domain.ErrNotSeries
	}
	return uc.catalog.ListSeasonsByTitleID(ctx, titleID)
}
