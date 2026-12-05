package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"

	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type UserRepository struct {
	queries *db.Queries
}

func NewUserRepository(
	queries *db.Queries,
) *UserRepository {
	return &UserRepository{
		queries: queries,
	}
}

func (r *UserRepository) Create(
	ctx context.Context,
	email string,
	passwordHash string,
) (domain.User, error) {

	row, err := r.queries.CreateUser(
		ctx,
		db.CreateUserParams{
			Email:        email,
			PasswordHash: passwordHash,
		},
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, domain.ErrEmailAlreadyExists
		}

		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return domain.User{
		ID:        row.ID,
		Email:     row.Email,
		Role:      domain.Role(row.Role),
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {

	row, err := r.queries.GetUserByEmail(ctx, email)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}

		return domain.User{}, fmt.Errorf("get user by email: %w", err)
	}

	return domain.User{
		ID:           row.ID,
		Email:        row.Email,
		Role:         domain.Role(row.Role),
		PasswordHash: row.PasswordHash,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}, nil
}

func (r *UserRepository) GetByID(
	ctx context.Context,
	id string,
) (domain.User, error) {
	userID, err := parseUserID(id)
	if err != nil {
		return domain.User{}, err
	}

	row, err := r.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}

		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return toDomainUser(
		row.ID,
		row.Email,
		domain.Role(row.Role),
		row.PasswordHash,
		row.CreatedAt.Time,
		row.UpdatedAt.Time,
	), nil
}

func (r *UserRepository) GetRoleByID(
	ctx context.Context,
	id string,
) (domain.Role, error) {
	userID, err := parseUserID(id)
	if err != nil {
		return "", err
	}

	role, err := r.queries.GetUserRoleByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrUserNotFound
		}
		return "", fmt.Errorf("get user role by id: %w", err)
	}

	return domain.Role(role), nil
}

func (r *UserRepository) UpdateEmail(
	ctx context.Context,
	id string,
	email string,
) (domain.User, error) {
	userID, err := parseUserID(id)
	if err != nil {
		return domain.User{}, err
	}

	row, err := r.queries.UpdateUserEmail(ctx, db.UpdateUserEmailParams{
		ID:    userID,
		Email: email,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, domain.ErrEmailAlreadyExists
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}

		return domain.User{}, fmt.Errorf("update user email: %w", err)
	}

	return toDomainUser(
		row.ID,
		row.Email,
		domain.Role(row.Role),
		row.PasswordHash,
		row.CreatedAt.Time,
		row.UpdatedAt.Time,
	), nil
}

func (r *UserRepository) UpdatePassword(
	ctx context.Context,
	id string,
	passwordHash string,
) error {
	userID, err := parseUserID(id)
	if err != nil {
		return err
	}

	rowsAffected, err := r.queries.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	if rowsAffected == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func parseUserID(id string) (pgtype.UUID, error) {
	var userID pgtype.UUID
	if err := userID.Scan(id); err != nil {
		return pgtype.UUID{}, domain.ErrUserNotFound
	}

	return userID, nil
}

func toDomainUser(
	id string,
	email string,
	role domain.Role,
	passwordHash string,
	createdAt time.Time,
	updatedAt time.Time,
) domain.User {
	return domain.User{
		ID:           id,
		Email:        email,
		Role:         role,
		PasswordHash: passwordHash,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}
}
