package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
)

type CreateProfileUseCase struct {
	profiles ProfileRepository
}

func NewCreateProfileUseCase(profiles ProfileRepository) *CreateProfileUseCase {
	return &CreateProfileUseCase{profiles: profiles}
}

func (uc *CreateProfileUseCase) Execute(
	ctx context.Context,
	userID string,
	name string,
) (domain.Profile, error) {
	normalizedName, err := normalizeProfileName(name)
	if err != nil {
		return domain.Profile{}, err
	}

	return uc.profiles.Create(ctx, userID, normalizedName)
}
