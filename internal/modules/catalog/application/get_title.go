package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type GetTitleUseCase struct {
	catalog CatalogRepository
}

func NewGetTitleUseCase(catalog CatalogRepository) *GetTitleUseCase {
	return &GetTitleUseCase{catalog: catalog}
}

func (uc *GetTitleUseCase) Execute(ctx context.Context, titleID string) (domain.Title, error) {
	title, err := uc.catalog.GetTitleByID(ctx, titleID)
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
