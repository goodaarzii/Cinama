package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

const (
	DefaultFeaturedTitlesLimit int32 = 5
	MaxFeaturedTitlesLimit     int32 = 20
)

type FeaturedTitlesReader interface {
	ListFeaturedTitles(context.Context, int32) ([]domain.Title, error)
}

type ListFeaturedTitlesUseCase struct {
	catalog FeaturedTitlesReader
}

func NewListFeaturedTitlesUseCase(catalog FeaturedTitlesReader) *ListFeaturedTitlesUseCase {
	return &ListFeaturedTitlesUseCase{catalog: catalog}
}

func (uc *ListFeaturedTitlesUseCase) Execute(ctx context.Context, limit int32) ([]domain.Title, error) {
	if limit == 0 {
		limit = DefaultFeaturedTitlesLimit
	}
	if limit < 1 || limit > MaxFeaturedTitlesLimit {
		return nil, domain.ErrInvalidFilter
	}
	return uc.catalog.ListFeaturedTitles(ctx, limit)
}
