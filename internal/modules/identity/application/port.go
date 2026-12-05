package application

import (
	"context"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type UserRepository interface {
	Create(ctx context.Context, email, passwordHash string) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
	GetRoleByID(ctx context.Context, id string) (domain.Role, error)
	UpdateEmail(ctx context.Context, id, email string) (domain.User, error)
	UpdatePassword(ctx context.Context, id, passwordHash string) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encodedHash string) error
}

type TokenService interface {
	Generate(userID string) (string, time.Time, error)
	Verify(token string) (string, error)
}
