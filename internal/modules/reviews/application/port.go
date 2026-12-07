package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/reviews/domain"
)

type ReviewRepository interface {
	List(ctx context.Context, titleID string, page, pageSize int32, offset int64, sort domain.ReviewSort) (domain.ReviewList, error)
	GetOwn(ctx context.Context, userID, profileID, titleID string) (domain.Review, error)
	Create(ctx context.Context, userID, profileID, titleID string, rating int32, body string) (domain.Review, error)
	Update(ctx context.Context, userID, profileID, titleID string, rating int32, body string) (domain.Review, error)
	Delete(ctx context.Context, userID, profileID, titleID string) error
}
