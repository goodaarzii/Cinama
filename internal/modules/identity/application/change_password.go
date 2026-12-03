package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type ChangePasswordInput struct {
	CurrentPassword string
	NewPassword     string
}

type ChangePasswordUseCase struct {
	users     UserRepository
	passwords PasswordHasher
}

func NewChangePasswordUseCase(
	users UserRepository,
	passwords PasswordHasher,
) *ChangePasswordUseCase {
	return &ChangePasswordUseCase{
		users:     users,
		passwords: passwords,
	}
}

func (uc *ChangePasswordUseCase) Execute(
	ctx context.Context,
	userID string,
	input ChangePasswordInput,
) error {
	if input.CurrentPassword == "" {
		return domain.ErrInvalidCurrentPassword
	}
	if err := validatePassword(input.NewPassword); err != nil {
		return err
	}

	user, err := uc.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := uc.passwords.Verify(input.CurrentPassword, user.PasswordHash); err != nil {
		return domain.ErrInvalidCurrentPassword
	}

	passwordHash, err := uc.passwords.Hash(input.NewPassword)
	if err != nil {
		return err
	}

	return uc.users.UpdatePassword(ctx, userID, passwordHash)
}
