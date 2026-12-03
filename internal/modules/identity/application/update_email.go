package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type UpdateEmailUseCase struct {
	users UserRepository
}

func NewUpdateEmailUseCase(users UserRepository) *UpdateEmailUseCase {
	return &UpdateEmailUseCase{users: users}
}

func (uc *UpdateEmailUseCase) Execute(
	ctx context.Context,
	userID string,
	email string,
) (domain.User, error) {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return domain.User{}, err
	}

	return uc.users.UpdateEmail(ctx, userID, normalizedEmail)
}
