package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type ListGenresUseCase struct {
	catalog CatalogRepository
}

func NewListGenresUseCase(catalog CatalogRepository) *ListGenresUseCase {
	return &ListGenresUseCase{catalog: catalog}
}

func (uc *ListGenresUseCase) Execute(ctx context.Context) ([]domain.Genre, error) {
	return uc.catalog.ListGenres(ctx)
}
