package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
)

type ProfileRepository interface {
	ListByUserID(ctx context.Context, userID string) ([]domain.Profile, error)
	GetByID(ctx context.Context, userID, profileID string) (domain.Profile, error)
	Create(ctx context.Context, userID, name string) (domain.Profile, error)
	Update(ctx context.Context, userID, profileID, name string) (domain.Profile, error)
	Delete(ctx context.Context, userID, profileID string) error
}
