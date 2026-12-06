package postgres

import (
	"context"
	"errors"

	"github.com/goodaarzii/Cinama/internal/modules/playback/domain"
	profilesdomain "github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
	profilespostgres "github.com/goodaarzii/Cinama/internal/modules/profiles/infrastructure/postgres"
)

type ProfileOwnershipAdapter struct {
	profiles *profilespostgres.ProfileRepository
}

func NewProfileOwnershipAdapter(profiles *profilespostgres.ProfileRepository) *ProfileOwnershipAdapter {
	return &ProfileOwnershipAdapter{profiles: profiles}
}

func (a *ProfileOwnershipAdapter) CheckProfileOwnership(ctx context.Context, userID, profileID string) error {
	_, err := a.profiles.GetByID(ctx, userID, profileID)
	if errors.Is(err, profilesdomain.ErrProfileNotFound) {
		return domain.ErrProfileNotFound
	}
	return err
}
