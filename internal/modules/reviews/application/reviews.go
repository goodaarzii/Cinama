package application

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/goodaarzii/Cinama/internal/modules/reviews/domain"
)

const (
	DefaultPageSize   int32 = 10
	MaximumPageSize   int32 = 50
	MaximumBodyLength       = 2000
)

type ListReviewsUseCase struct {
	reviews ReviewRepository
}

func NewListReviewsUseCase(reviews ReviewRepository) *ListReviewsUseCase {
	return &ListReviewsUseCase{reviews: reviews}
}

func (uc *ListReviewsUseCase) Execute(ctx context.Context, titleID string, page, pageSize int32, sort domain.ReviewSort) (domain.ReviewList, error) {
	if strings.TrimSpace(titleID) == "" {
		return domain.ReviewList{}, domain.ErrInvalidInput
	}
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = DefaultPageSize
	}
	if sort == "" {
		sort = domain.ReviewSortNewest
	}
	if page < 1 || pageSize < 1 || pageSize > MaximumPageSize ||
		(sort != domain.ReviewSortNewest && sort != domain.ReviewSortHighest && sort != domain.ReviewSortLowest) {
		return domain.ReviewList{}, domain.ErrInvalidInput
	}
	offset := int64(page-1) * int64(pageSize)
	return uc.reviews.List(ctx, strings.TrimSpace(titleID), page, pageSize, offset, sort)
}

type GetOwnReviewUseCase struct {
	reviews ReviewRepository
}

func NewGetOwnReviewUseCase(reviews ReviewRepository) *GetOwnReviewUseCase {
	return &GetOwnReviewUseCase{reviews: reviews}
}

func (uc *GetOwnReviewUseCase) Execute(ctx context.Context, userID, profileID, titleID string) (domain.Review, error) {
	userID = strings.TrimSpace(userID)
	profileID = strings.TrimSpace(profileID)
	titleID = strings.TrimSpace(titleID)
	if userID == "" || profileID == "" || titleID == "" {
		return domain.Review{}, domain.ErrInvalidInput
	}
	return uc.reviews.GetOwn(ctx, userID, profileID, titleID)
}

type CreateReviewUseCase struct {
	reviews ReviewRepository
}

func NewCreateReviewUseCase(reviews ReviewRepository) *CreateReviewUseCase {
	return &CreateReviewUseCase{reviews: reviews}
}

func (uc *CreateReviewUseCase) Execute(ctx context.Context, userID, profileID, titleID string, rating int32, body string) (domain.Review, error) {
	userID, profileID, titleID, body, err := validateReviewInput(userID, profileID, titleID, rating, body)
	if err != nil {
		return domain.Review{}, err
	}
	return uc.reviews.Create(ctx, userID, profileID, titleID, rating, body)
}

type UpdateReviewUseCase struct {
	reviews ReviewRepository
}

func NewUpdateReviewUseCase(reviews ReviewRepository) *UpdateReviewUseCase {
	return &UpdateReviewUseCase{reviews: reviews}
}

func (uc *UpdateReviewUseCase) Execute(ctx context.Context, userID, profileID, titleID string, rating int32, body string) (domain.Review, error) {
	userID, profileID, titleID, body, err := validateReviewInput(userID, profileID, titleID, rating, body)
	if err != nil {
		return domain.Review{}, err
	}
	return uc.reviews.Update(ctx, userID, profileID, titleID, rating, body)
}

type DeleteReviewUseCase struct {
	reviews ReviewRepository
}

func NewDeleteReviewUseCase(reviews ReviewRepository) *DeleteReviewUseCase {
	return &DeleteReviewUseCase{reviews: reviews}
}

func (uc *DeleteReviewUseCase) Execute(ctx context.Context, userID, profileID, titleID string) error {
	userID = strings.TrimSpace(userID)
	profileID = strings.TrimSpace(profileID)
	titleID = strings.TrimSpace(titleID)
	if userID == "" || profileID == "" || titleID == "" {
		return domain.ErrInvalidInput
	}
	return uc.reviews.Delete(ctx, userID, profileID, titleID)
}

func validateReviewInput(userID, profileID, titleID string, rating int32, body string) (string, string, string, string, error) {
	userID = strings.TrimSpace(userID)
	profileID = strings.TrimSpace(profileID)
	titleID = strings.TrimSpace(titleID)
	body = strings.TrimSpace(body)
	if userID == "" || profileID == "" || titleID == "" || rating < 1 || rating > 5 ||
		!utf8.ValidString(body) || utf8.RuneCountInString(body) > MaximumBodyLength {
		return "", "", "", "", domain.ErrInvalidInput
	}
	return userID, profileID, titleID, body, nil
}
