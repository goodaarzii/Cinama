package application

import (
	"context"
	"net/mail"
	"strings"
	"unicode/utf8"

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

	email := strings.ToLower(strings.TrimSpace(input.Email))

	if email == "" || len(email) > 254 {
		return domain.User{}, domain.ErrInvalidEmail
	}

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return domain.User{}, domain.ErrInvalidEmail
	}

	passwordLength := utf8.RuneCountInString(input.Password)

	if !utf8.ValidString(input.Password) ||
		passwordLength < 12 ||
		passwordLength > 128 {
		return domain.User{}, domain.ErrInvalidPassword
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
