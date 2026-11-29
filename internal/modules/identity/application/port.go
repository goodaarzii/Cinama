package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type UserRepository interface {
	Create(
		ctx context.Context,
		email string,
		passwordHash string,
	) (domain.User, error)

	GetByEmail(
		ctx context.Context,
		email string,
	) (domain.User, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)

	Verify(password string, encodedHash string) error
}
