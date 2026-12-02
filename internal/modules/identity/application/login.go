package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	User      domain.User
	Token     string
	ExpiresAt time.Time
}

type LoginUseCase struct {
	users          UserRepository
	passwordHasher PasswordHasher
	tokenService   TokenService
}

func NewLoginUseCase(
	users UserRepository,
	passwordHasher PasswordHasher,
	tokenService TokenService,
) *LoginUseCase {
	return &LoginUseCase{
		users:          users,
		passwordHasher: passwordHasher,
		tokenService:   tokenService,
	}
}

func (uc *LoginUseCase) Execute(
	ctx context.Context,
	input LoginInput,
) (LoginOutput, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if email == "" || input.Password == "" {
		return LoginOutput{}, domain.ErrInvalidCredentials
	}

	user, err := uc.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return LoginOutput{}, domain.ErrInvalidCredentials
		}

		return LoginOutput{}, err
	}

	if err := uc.passwordHasher.Verify(input.Password, user.PasswordHash); err != nil {
		return LoginOutput{}, domain.ErrInvalidCredentials
	}

	token, expiresAt, err := uc.tokenService.Generate(user.ID)
	if err != nil {
		return LoginOutput{}, err
	}

	return LoginOutput{
		User:      user,
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}
