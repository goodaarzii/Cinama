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
	person, err := uc.catalog.GetPersonByID(ctx, personID)
	if err != nil {
		return domain.Person{}, err
	}
	person.Credits, err = uc.catalog.ListPersonCredits(ctx, personID)
	if err != nil {
		return domain.Person{}, err
	}
	return person, nil
}
