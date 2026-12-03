package application

import "context"

type DeleteProfileUseCase struct {
	profiles ProfileRepository
}

func NewDeleteProfileUseCase(profiles ProfileRepository) *DeleteProfileUseCase {
	return &DeleteProfileUseCase{profiles: profiles}
}

func (uc *DeleteProfileUseCase) Execute(
	ctx context.Context,
	userID string,
	profileID string,
) error {
	return uc.profiles.Delete(ctx, userID, profileID)
}
