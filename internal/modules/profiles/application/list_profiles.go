package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
)

type ListProfilesUseCase struct {
	profiles ProfileRepository
}

func NewListProfilesUseCase(profiles ProfileRepository) *ListProfilesUseCase {
	return &ListProfilesUseCase{profiles: profiles}
}

func (uc *ListProfilesUseCase) Execute(
	ctx context.Context,
	userID string,
) ([]domain.Profile, error) {
	return uc.profiles.ListByUserID(ctx, userID)
}
