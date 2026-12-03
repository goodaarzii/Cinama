package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
)

type UpdateProfileUseCase struct {
	profiles ProfileRepository
}

func NewUpdateProfileUseCase(profiles ProfileRepository) *UpdateProfileUseCase {
	return &UpdateProfileUseCase{profiles: profiles}
}

func (uc *UpdateProfileUseCase) Execute(
	ctx context.Context,
	userID string,
	profileID string,
	name string,
) (domain.Profile, error) {
	normalizedName, err := normalizeProfileName(name)
	if err != nil {
		return domain.Profile{}, err
	}

	return uc.profiles.Update(ctx, userID, profileID, normalizedName)
}
