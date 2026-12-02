package application

import (
	"context"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type UserRepository interface {
	Create(ctx context.Context, email, passwordHash string) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encodedHash string) error
}

type TokenService interface {
	Generate(userID string) (string, time.Time, error)
	Verify(token string) (string, error)
}
