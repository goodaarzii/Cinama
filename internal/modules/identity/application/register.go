package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type RegisterInput struct {
	Email    string
	Password string
}

type RegisterUseCase struct {
	users     UserRepository
	passwords PasswordHasher
}

func NewRegisterUseCase(
	users UserRepository,
	passwords PasswordHasher,
) *RegisterUseCase {
	return &RegisterUseCase{
		users:     users,
		passwords: passwords,
	}
}

func (uc *RegisterUseCase) Execute(
	ctx context.Context,
	input RegisterInput,
) (domain.User, error) {
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return domain.User{}, err
	}

	if err := validatePassword(input.Password); err != nil {
		return domain.User{}, err
	}

	passwordHash, err := uc.passwords.Hash(input.Password)
	if err != nil {
		return domain.User{}, err
	}

	user, err := uc.users.Create(
		ctx,
		email,
		passwordHash,
	)
	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}
