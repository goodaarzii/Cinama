package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type ProfileRepository struct {
	queries *db.Queries
}

func NewProfileRepository(queries *db.Queries) *ProfileRepository {
	return &ProfileRepository{queries: queries}
}

func (r *ProfileRepository) ListByUserID(
	ctx context.Context,
	userID string,
) ([]domain.Profile, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return nil, domain.ErrProfileNotFound
	}

	rows, err := r.queries.ListProfilesByUserID(ctx, parsedUserID)
	if err != nil {
		return nil, fmt.Errorf("list profiles by user id: %w", err)
	}

	profiles := make([]domain.Profile, 0, len(rows))
	for _, row := range rows {
		profiles = append(profiles, toDomainProfile(
			row.ID,
			row.UserID,
			row.Name,
			row.CreatedAt.Time,
			row.UpdatedAt.Time,
		))
	}

	return profiles, nil
}

func (r *ProfileRepository) GetByID(
	ctx context.Context,
	userID string,
	profileID string,
) (domain.Profile, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return domain.Profile{}, domain.ErrProfileNotFound
	}
	parsedProfileID, err := parseUUID(profileID)
	if err != nil {
		return domain.Profile{}, domain.ErrProfileNotFound
	}

	row, err := r.queries.GetProfileByID(ctx, db.GetProfileByIDParams{
		ID:     parsedProfileID,
		UserID: parsedUserID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Profile{}, domain.ErrProfileNotFound
		}
		return domain.Profile{}, fmt.Errorf("get profile by id: %w", err)
	}

	return toDomainProfile(row.ID, row.UserID, row.Name, row.CreatedAt.Time, row.UpdatedAt.Time), nil
}

func (r *ProfileRepository) Create(
	ctx context.Context,
	userID string,
	name string,
) (domain.Profile, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return domain.Profile{}, domain.ErrProfileNotFound
	}

	row, err := r.queries.CreateProfile(ctx, db.CreateProfileParams{
		UserID: parsedUserID,
		Name:   name,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Profile{}, domain.ErrProfileNameTaken
		}
		return domain.Profile{}, fmt.Errorf("create profile: %w", err)
	}

	return toDomainProfile(row.ID, row.UserID, row.Name, row.CreatedAt.Time, row.UpdatedAt.Time), nil
}

func (r *ProfileRepository) Update(
	ctx context.Context,
	userID string,
	profileID string,
	name string,
) (domain.Profile, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return domain.Profile{}, domain.ErrProfileNotFound
	}
	parsedProfileID, err := parseUUID(profileID)
	if err != nil {
		return domain.Profile{}, domain.ErrProfileNotFound
	}

	row, err := r.queries.UpdateProfile(ctx, db.UpdateProfileParams{
		Name:   name,
		ID:     parsedProfileID,
		UserID: parsedUserID,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Profile{}, domain.ErrProfileNameTaken
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Profile{}, domain.ErrProfileNotFound
		}
		return domain.Profile{}, fmt.Errorf("update profile: %w", err)
	}

	return toDomainProfile(row.ID, row.UserID, row.Name, row.CreatedAt.Time, row.UpdatedAt.Time), nil
}

func (r *ProfileRepository) Delete(
	ctx context.Context,
	userID string,
	profileID string,
) error {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return domain.ErrProfileNotFound
	}
	parsedProfileID, err := parseUUID(profileID)
	if err != nil {
		return domain.ErrProfileNotFound
	}

	rowsAffected, err := r.queries.DeleteProfile(ctx, db.DeleteProfileParams{
		ID:     parsedProfileID,
		UserID: parsedUserID,
	})
	if err != nil {
		return fmt.Errorf("delete profile: %w", err)
	}
	if rowsAffected == 0 {
		return domain.ErrProfileNotFound
	}

	return nil
}

func parseUUID(id string) (pgtype.UUID, error) {
	var parsedID pgtype.UUID
	if err := parsedID.Scan(id); err != nil {
		return pgtype.UUID{}, err
	}
	return parsedID, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "profiles_user_name_unique_idx"
}

func toDomainProfile(
	id string,
	userID string,
	name string,
	createdAt time.Time,
	updatedAt time.Time,
) domain.Profile {
	return domain.Profile{
		ID:        id,
		UserID:    userID,
		Name:      name,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}
