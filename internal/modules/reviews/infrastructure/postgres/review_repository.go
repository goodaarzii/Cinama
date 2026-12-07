package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/goodaarzii/Cinama/internal/modules/reviews/domain"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type ReviewRepository struct {
	queries *db.Queries
}

func NewReviewRepository(queries *db.Queries) *ReviewRepository {
	return &ReviewRepository{queries: queries}
}

func (r *ReviewRepository) List(
	ctx context.Context,
	titleID string,
	page, pageSize int32,
	offset int64,
	sort domain.ReviewSort,
) (domain.ReviewList, error) {
	parsedTitleID, err := parseUUID(titleID)
	if err != nil {
		return domain.ReviewList{}, domain.ErrInvalidInput
	}
	active, err := r.queries.ActiveCatalogTitleExists(ctx, parsedTitleID)
	if err != nil {
		return domain.ReviewList{}, fmt.Errorf("check active review title: %w", err)
	}
	if !active {
		return domain.ReviewList{}, domain.ErrTitleNotFound
	}

	summary, err := r.queries.GetTitleReviewSummary(ctx, parsedTitleID)
	if err != nil {
		return domain.ReviewList{}, fmt.Errorf("get title review summary: %w", err)
	}
	rows, err := r.queries.ListTitleReviews(ctx, db.ListTitleReviewsParams{
		TitleID:   parsedTitleID,
		PageSize:  pageSize,
		RowOffset: offset,
		Sort:      string(sort),
	})
	if err != nil {
		return domain.ReviewList{}, fmt.Errorf("list title reviews: %w", err)
	}

	result := domain.ReviewList{
		AverageRating: summary.AverageRating,
		ReviewCount:   summary.ReviewCount,
		Reviews:       make([]domain.Review, 0, len(rows)),
		Pagination: domain.Pagination{
			Page:       page,
			PageSize:   pageSize,
			TotalCount: summary.ReviewCount,
		},
	}
	for _, row := range rows {
		result.Reviews = append(result.Reviews, toDomainReview(
			row.ID,
			row.TitleID,
			row.ProfileID,
			row.ProfileName,
			int32(row.Rating),
			row.Body,
			row.CreatedAt,
			row.UpdatedAt,
		))
	}
	result.Pagination.TotalPages = totalPages(summary.ReviewCount, pageSize)
	return result, nil
}

func (r *ReviewRepository) Create(
	ctx context.Context,
	userID, profileID, titleID string,
	rating int32,
	body string,
) (domain.Review, error) {
	parsedUserID, parsedProfileID, parsedTitleID, err := parseReviewIDs(userID, profileID, titleID)
	if err != nil {
		return domain.Review{}, err
	}
	if err := r.ensureProfile(ctx, parsedUserID, parsedProfileID); err != nil {
		return domain.Review{}, err
	}
	if err := r.ensureActiveTitle(ctx, parsedTitleID); err != nil {
		return domain.Review{}, err
	}

	rowsAffected, err := r.queries.CreateTitleReview(ctx, db.CreateTitleReviewParams{
		TitleID:   parsedTitleID,
		ProfileID: parsedProfileID,
		UserID:    parsedUserID,
		Rating:    int16(rating),
		Body:      body,
	})
	if err != nil {
		return domain.Review{}, fmt.Errorf("create title review: %w", err)
	}
	if rowsAffected == 0 {
		return domain.Review{}, domain.ErrReviewAlreadyExists
	}
	return r.getReview(ctx, parsedProfileID, parsedTitleID)
}

func (r *ReviewRepository) GetOwn(ctx context.Context, userID, profileID, titleID string) (domain.Review, error) {
	parsedUserID, parsedProfileID, parsedTitleID, err := parseReviewIDs(userID, profileID, titleID)
	if err != nil {
		return domain.Review{}, err
	}
	if err := r.ensureProfile(ctx, parsedUserID, parsedProfileID); err != nil {
		return domain.Review{}, err
	}
	if err := r.ensureActiveTitle(ctx, parsedTitleID); err != nil {
		return domain.Review{}, err
	}
	review, err := r.getReview(ctx, parsedProfileID, parsedTitleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Review{}, domain.ErrReviewNotFound
	}
	return review, err
}

func (r *ReviewRepository) Update(
	ctx context.Context,
	userID, profileID, titleID string,
	rating int32,
	body string,
) (domain.Review, error) {
	parsedUserID, parsedProfileID, parsedTitleID, err := parseReviewIDs(userID, profileID, titleID)
	if err != nil {
		return domain.Review{}, err
	}
	if err := r.ensureProfile(ctx, parsedUserID, parsedProfileID); err != nil {
		return domain.Review{}, err
	}
	if err := r.ensureActiveTitle(ctx, parsedTitleID); err != nil {
		return domain.Review{}, err
	}

	rowsAffected, err := r.queries.UpdateTitleReview(ctx, db.UpdateTitleReviewParams{
		TitleID:   parsedTitleID,
		ProfileID: parsedProfileID,
		UserID:    parsedUserID,
		Rating:    int16(rating),
		Body:      body,
	})
	if err != nil {
		return domain.Review{}, fmt.Errorf("update title review: %w", err)
	}
	if rowsAffected == 0 {
		return domain.Review{}, domain.ErrReviewNotFound
	}
	return r.getReview(ctx, parsedProfileID, parsedTitleID)
}

func (r *ReviewRepository) Delete(ctx context.Context, userID, profileID, titleID string) error {
	parsedUserID, parsedProfileID, parsedTitleID, err := parseReviewIDs(userID, profileID, titleID)
	if err != nil {
		return err
	}
	if err := r.ensureProfile(ctx, parsedUserID, parsedProfileID); err != nil {
		return err
	}
	rowsAffected, err := r.queries.DeleteTitleReview(ctx, db.DeleteTitleReviewParams{
		TitleID:   parsedTitleID,
		ProfileID: parsedProfileID,
		UserID:    parsedUserID,
	})
	if err != nil {
		return fmt.Errorf("delete title review: %w", err)
	}
	if rowsAffected == 0 {
		return domain.ErrReviewNotFound
	}
	return nil
}

func (r *ReviewRepository) ensureProfile(ctx context.Context, userID, profileID pgtype.UUID) error {
	exists, err := r.queries.ProfileBelongsToUser(ctx, db.ProfileBelongsToUserParams{
		ProfileID: profileID,
		UserID:    userID,
	})
	if err != nil {
		return fmt.Errorf("check review profile ownership: %w", err)
	}
	if !exists {
		return domain.ErrProfileNotFound
	}
	return nil
}

func (r *ReviewRepository) ensureActiveTitle(ctx context.Context, titleID pgtype.UUID) error {
	active, err := r.queries.ActiveCatalogTitleExists(ctx, titleID)
	if err != nil {
		return fmt.Errorf("check active review title: %w", err)
	}
	if !active {
		return domain.ErrTitleNotFound
	}
	return nil
}

func (r *ReviewRepository) getReview(ctx context.Context, profileID, titleID pgtype.UUID) (domain.Review, error) {
	row, err := r.queries.GetTitleReviewByProfile(ctx, db.GetTitleReviewByProfileParams{
		TitleID:   titleID,
		ProfileID: profileID,
	})
	if err != nil {
		return domain.Review{}, fmt.Errorf("get title review: %w", err)
	}
	return toDomainReview(
		row.ID,
		row.TitleID,
		row.ProfileID,
		row.ProfileName,
		int32(row.Rating),
		row.Body,
		row.CreatedAt,
		row.UpdatedAt,
	), nil
}

func parseReviewIDs(userID, profileID, titleID string) (pgtype.UUID, pgtype.UUID, pgtype.UUID, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, pgtype.UUID{}, domain.ErrInvalidInput
	}
	parsedProfileID, err := parseUUID(profileID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, pgtype.UUID{}, domain.ErrInvalidInput
	}
	parsedTitleID, err := parseUUID(titleID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, pgtype.UUID{}, domain.ErrInvalidInput
	}
	return parsedUserID, parsedProfileID, parsedTitleID, nil
}

func parseUUID(id string) (pgtype.UUID, error) {
	var parsedID pgtype.UUID
	if err := parsedID.Scan(id); err != nil {
		return pgtype.UUID{}, err
	}
	return parsedID, nil
}

func toDomainReview(
	id, titleID, profileID, profileName string,
	rating int32,
	body string,
	createdAt, updatedAt pgtype.Timestamptz,
) domain.Review {
	return domain.Review{
		ID:          id,
		TitleID:     titleID,
		ProfileID:   profileID,
		ProfileName: profileName,
		Rating:      rating,
		Body:        body,
		CreatedAt:   createdAt.Time,
		UpdatedAt:   updatedAt.Time,
	}
}

func totalPages(totalCount int64, pageSize int32) int64 {
	if pageSize <= 0 {
		return 0
	}
	pages := totalCount / int64(pageSize)
	if totalCount%int64(pageSize) != 0 {
		pages++
	}
	return pages
}
