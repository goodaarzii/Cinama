package application

import "github.com/goodaarzii/Cinama/internal/modules/catalog/domain"

const (
	DefaultPageSize int32 = 20
	MaximumPageSize int32 = 100
)

type PageRequest struct {
	Page     int32
	PageSize int32
	Offset   int64
}

type PageMetadata struct {
	Page       int32 `json:"page"`
	PageSize   int32 `json:"page_size"`
	TotalCount int64 `json:"total_count"`
	TotalPages int64 `json:"total_pages"`
}

func normalizePage(page PageRequest) (PageRequest, PageMetadata, error) {
	if page.Page == 0 {
		page.Page = 1
	}
	if page.PageSize == 0 {
		page.PageSize = DefaultPageSize
	}
	if page.Page < 1 || page.PageSize < 1 || page.PageSize > MaximumPageSize {
		return PageRequest{}, PageMetadata{}, domain.ErrInvalidFilter
	}

	page.Offset = int64(page.Page-1) * int64(page.PageSize)
	return page, PageMetadata{Page: page.Page, PageSize: page.PageSize}, nil
}

func pageMetadata(page PageRequest, totalCount int64) PageMetadata {
	pages := totalCount / int64(page.PageSize)
	if totalCount%int64(page.PageSize) != 0 {
		pages++
	}
	return PageMetadata{
		Page:       page.Page,
		PageSize:   page.PageSize,
		TotalCount: totalCount,
		TotalPages: pages,
	}
}
