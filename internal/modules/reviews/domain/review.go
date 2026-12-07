package domain

import "time"

type ReviewSort string

const (
	ReviewSortNewest  ReviewSort = "newest"
	ReviewSortHighest ReviewSort = "highest"
	ReviewSortLowest  ReviewSort = "lowest"
)

type Review struct {
	ID          string
	TitleID     string
	ProfileID   string
	ProfileName string
	Rating      int32
	Body        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Pagination struct {
	Page       int32
	PageSize   int32
	TotalCount int64
	TotalPages int64
}

type ReviewList struct {
	AverageRating float64
	ReviewCount   int64
	Reviews       []Review
	Pagination    Pagination
}
