package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type GetPersonUseCase struct {
	catalog CatalogRepository
}

func NewGetPersonUseCase(catalog CatalogRepository) *GetPersonUseCase {
	return &GetPersonUseCase{catalog: catalog}
}

func (uc *GetPersonUseCase) Execute(ctx context.Context, personID string) (domain.Person, error) {
	return uc.catalog.GetPersonByID(ctx, personID)
}
