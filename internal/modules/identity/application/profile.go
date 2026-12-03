package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type ProfileUseCase struct {
	users UserRepository
}

func NewProfileUseCase(users UserRepository) *ProfileUseCase {
	return &ProfileUseCase{users: users}
}

func (uc *ProfileUseCase) Execute(ctx context.Context, userID string) (domain.User, error) {
	return uc.users.GetByID(ctx, userID)
}
