package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/goodaarzii/Cinama/internal/modules/subscription/application"
	"github.com/goodaarzii/Cinama/internal/modules/subscription/domain"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool, queries *db.Queries) *SubscriptionRepository {
	return &SubscriptionRepository{queries: queries, pool: pool}
}

func (r *SubscriptionRepository) ListPlans(ctx context.Context) ([]domain.Plan, error) {
	rows, err := r.queries.ListSubscriptionPlans(ctx)
	if err != nil {
		return nil, fmt.Errorf("list subscription plans: %w", err)
	}
	plans := make([]domain.Plan, 0, len(rows))
	for _, row := range rows {
		plans = append(plans, toPlan(row))
	}
	return plans, nil
}

func (r *SubscriptionRepository) CreatePlan(ctx context.Context, input application.CreatePlanInput) (domain.Plan, error) {
	row, err := r.queries.CreateSubscriptionPlan(ctx, db.CreateSubscriptionPlanParams{
		Code:         input.Code,
		Name:         input.Name,
		Description:  input.Description,
		DurationDays: input.DurationDays,
		CanPlay:      input.CanPlay,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.Plan{}, domain.ErrPlanAlreadyExists
		}
		return domain.Plan{}, fmt.Errorf("create subscription plan: %w", err)
	}
	return toCreatedPlan(row), nil
}

func (r *SubscriptionRepository) Create(ctx context.Context, userID, planCode string) (domain.Subscription, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return domain.Subscription{}, domain.ErrInvalidInput
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Subscription{}, fmt.Errorf("begin subscription transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	txQueries := db.New(tx)
	if err := txQueries.ExpireUserSubscriptions(ctx, parsedUserID); err != nil {
		return domain.Subscription{}, fmt.Errorf("expire previous subscription: %w", err)
	}
	row, err := txQueries.CreateUserSubscription(ctx, db.CreateUserSubscriptionParams{
		PlanCode: planCode,
		UserID:   parsedUserID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Subscription{}, domain.ErrPlanNotFound
		}
		if isActiveSubscriptionUniqueViolation(err) {
			return domain.Subscription{}, domain.ErrSubscriptionAlreadyActive
		}
		return domain.Subscription{}, fmt.Errorf("create user subscription: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Subscription{}, fmt.Errorf("commit subscription transaction: %w", err)
	}
	return toCreatedSubscription(row), nil
}

func (r *SubscriptionRepository) GetLatestByUserID(ctx context.Context, userID string) (*domain.Subscription, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	row, err := r.queries.GetLatestUserSubscription(ctx, parsedUserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get latest user subscription: %w", err)
	}
	return toLatestSubscription(row), nil
}

func (r *SubscriptionRepository) CancelLatest(ctx context.Context, userID string) (domain.Subscription, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return domain.Subscription{}, domain.ErrInvalidInput
	}
	row, err := r.queries.CancelLatestUserSubscription(ctx, parsedUserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Subscription{}, domain.ErrSubscriptionNotFound
		}
		return domain.Subscription{}, fmt.Errorf("cancel user subscription: %w", err)
	}
	return toCancelledSubscription(row), nil
}

func (r *SubscriptionRepository) HasPlaybackEntitlement(ctx context.Context, userID string) (bool, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return false, domain.ErrInvalidInput
	}
	allowed, err := r.queries.HasPlaybackEntitlement(ctx, parsedUserID)
	if err != nil {
		return false, fmt.Errorf("check playback entitlement: %w", err)
	}
	return allowed, nil
}

func toCreatedSubscription(row db.CreateUserSubscriptionRow) domain.Subscription {
	return domain.Subscription{
		ID:        row.ID,
		UserID:    row.UserID,
		Plan:      domain.Plan{ID: row.PlanID, Code: row.PlanCode, Name: row.PlanName, Description: row.PlanDescription, DurationDays: row.PlanDurationDays, IsFree: row.PlanIsFree, CanPlay: row.PlanCanPlay},
		Status:    domain.SubscriptionStatus(row.Status),
		StartsAt:  row.StartsAt.Time,
		EndsAt:    row.EndsAt.Time,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}
}

func toLatestSubscription(row db.GetLatestUserSubscriptionRow) *domain.Subscription {
	subscription := domain.Subscription{
		ID:        row.ID,
		UserID:    row.UserID,
		Plan:      domain.Plan{ID: row.PlanID, Code: row.PlanCode, Name: row.PlanName, Description: row.PlanDescription, DurationDays: row.PlanDurationDays, IsFree: row.PlanIsFree, CanPlay: row.PlanCanPlay},
		Status:    domain.SubscriptionStatus(row.Status),
		StartsAt:  row.StartsAt.Time,
		EndsAt:    row.EndsAt.Time,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}
	if row.CancelledAt.Valid {
		cancelledAt := row.CancelledAt.Time
		subscription.CancelledAt = &cancelledAt
	}
	return &subscription
}

func toCancelledSubscription(row db.CancelLatestUserSubscriptionRow) domain.Subscription {
	cancelledAt := row.CancelledAt.Time
	return domain.Subscription{
		ID:          row.ID,
		UserID:      row.UserID,
		Plan:        domain.Plan{ID: row.PlanID, Code: row.PlanCode, Name: row.PlanName, Description: row.PlanDescription, DurationDays: row.PlanDurationDays, IsFree: row.PlanIsFree, CanPlay: row.PlanCanPlay},
		Status:      domain.SubscriptionStatus(row.Status),
		StartsAt:    row.StartsAt.Time,
		EndsAt:      row.EndsAt.Time,
		CancelledAt: &cancelledAt,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}

func toPlan(row db.ListSubscriptionPlansRow) domain.Plan {
	return domain.Plan{
		ID:           row.ID,
		Code:         row.Code,
		Name:         row.Name,
		Description:  row.Description,
		DurationDays: row.DurationDays,
		IsFree:       row.IsFree,
		CanPlay:      row.CanPlay,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}
}

func toCreatedPlan(row db.CreateSubscriptionPlanRow) domain.Plan {
	return domain.Plan{
		ID:           row.ID,
		Code:         row.Code,
		Name:         row.Name,
		Description:  row.Description,
		DurationDays: row.DurationDays,
		IsFree:       row.IsFree,
		CanPlay:      row.CanPlay,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}
}

func parseUUID(id string) (pgtype.UUID, error) {
	var parsedID pgtype.UUID
	if err := parsedID.Scan(id); err != nil {
		return pgtype.UUID{}, err
	}
	return parsedID, nil
}

func isActiveSubscriptionUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		pgErr.ConstraintName == "user_subscriptions_one_active_per_user_idx"
}
