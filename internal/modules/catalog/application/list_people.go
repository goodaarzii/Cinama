package application

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type ListPeopleUseCase struct {
	catalog CatalogRepository
}

func NewListPeopleUseCase(catalog CatalogRepository) *ListPeopleUseCase {
	return &ListPeopleUseCase{catalog: catalog}
}

func (uc *ListPeopleUseCase) Execute(
	ctx context.Context,
	search *string,
	page PageRequest,
) ([]domain.Person, PageMetadata, error) {
	page, _, err := normalizePage(page)
	if err != nil {
		return nil, PageMetadata{}, err
	}
	search = normalizeSearch(search)
	if search != nil && utf8.RuneCountInString(strings.TrimSpace(*search)) > 100 {
		return nil, PageMetadata{}, domain.ErrInvalidFilter
	}

	people, totalCount, err := uc.catalog.ListPeople(ctx, search, page)
	if err != nil {
		return nil, PageMetadata{}, err
	}
	return people, pageMetadata(page, totalCount), nil
}
