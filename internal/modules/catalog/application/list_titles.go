package application

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type TitleFilter struct {
	Search    *string
	Type      *domain.ContentType
	Year      *int32
	Genre     *string
	SortBy    string
	SortOrder string
}

type ListTitlesUseCase struct {
	catalog CatalogRepository
}

func NewListTitlesUseCase(catalog CatalogRepository) *ListTitlesUseCase {
	return &ListTitlesUseCase{catalog: catalog}
}

func (uc *ListTitlesUseCase) Execute(
	ctx context.Context,
	filter TitleFilter,
	page PageRequest,
) ([]domain.Title, PageMetadata, error) {
	page, _, err := normalizePage(page)
	if err != nil {
		return nil, PageMetadata{}, err
	}

	filter, err = normalizeTitleFilter(filter)
	if err != nil {
		return nil, PageMetadata{}, err
	}

	titles, totalCount, err := uc.catalog.ListTitles(ctx, filter, page)
	if err != nil {
		return nil, PageMetadata{}, err
	}

	return titles, pageMetadata(page, totalCount), nil
}

func normalizeTitleFilter(filter TitleFilter) (TitleFilter, error) {
	filter.Search = normalizeSearch(filter.Search)
	if filter.Search != nil && utf8.RuneCountInString(*filter.Search) > 100 {
		return TitleFilter{}, domain.ErrInvalidFilter
	}

	if filter.Type != nil {
		value := domain.ContentType(strings.ToLower(strings.TrimSpace(string(*filter.Type))))
		if value != domain.ContentTypeMovie && value != domain.ContentTypeSeries {
			return TitleFilter{}, domain.ErrInvalidFilter
		}
		filter.Type = &value
	}

	if filter.Year != nil && (*filter.Year < 1888 || *filter.Year > 2200) {
		return TitleFilter{}, domain.ErrInvalidFilter
	}

	if filter.Genre != nil {
		value := strings.ToLower(strings.TrimSpace(*filter.Genre))
		if !validSlug(value) {
			return TitleFilter{}, domain.ErrInvalidFilter
		}
		filter.Genre = &value
	}

	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	if filter.SortBy == "" {
		filter.SortBy = "release_date"
	}
	if filter.SortBy != "title" && filter.SortBy != "release_date" && filter.SortBy != "created_at" {
		return TitleFilter{}, domain.ErrInvalidFilter
	}

	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder == "" {
		filter.SortOrder = "desc"
	}
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		return TitleFilter{}, domain.ErrInvalidFilter
	}

	return filter, nil
}

func normalizeSearch(search *string) *string {
	if search == nil {
		return nil
	}
	value := strings.TrimSpace(*search)
	if value == "" {
		return nil
	}
	return &value
}

func validSlug(slug string) bool {
	if slug == "" || len(slug) > 100 || slug[0] == '-' || slug[len(slug)-1] == '-' {
		return false
	}
	previousHyphen := false
	for _, char := range slug {
		isHyphen := char == '-'
		if !isHyphen && (char < 'a' || char > 'z') && (char < '0' || char > '9') {
			return false
		}
		if isHyphen && previousHyphen {
			return false
		}
		previousHyphen = isHyphen
	}
	return true
}
