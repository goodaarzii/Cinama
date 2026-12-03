package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
)

type GetProfileUseCase struct {
	profiles ProfileRepository
}

func NewGetProfileUseCase(profiles ProfileRepository) *GetProfileUseCase {
	return &GetProfileUseCase{profiles: profiles}
}

func (uc *GetProfileUseCase) Execute(
	ctx context.Context,
	userID string,
	profileID string,
) (domain.Profile, error) {
	return uc.profiles.GetByID(ctx, userID, profileID)
}
