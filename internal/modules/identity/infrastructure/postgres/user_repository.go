package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"

	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
		CreatedAt: row.UpdatedAt.Time,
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
		PasswordHash: row.PasswordHash,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}, nil
}
