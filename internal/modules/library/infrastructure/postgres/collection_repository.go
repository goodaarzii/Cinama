package postgres

import (
	"context"
	"fmt"

	"github.com/goodaarzii/Cinama/internal/modules/library/domain"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type CollectionRepository struct {
	queries *db.Queries
}

func NewCollectionRepository(queries *db.Queries) *CollectionRepository {
	return &CollectionRepository{queries: queries}
}

func (r *CollectionRepository) List(
	ctx context.Context,
	userID, profileID string,
	collection domain.Collection,
) ([]domain.SavedTitle, error) {
	parsedUserID, parsedProfileID, err := parseCollectionIDs(userID, profileID)
	if err != nil {
		return nil, err
	}
	if err := r.ensureProfile(ctx, parsedUserID, parsedProfileID); err != nil {
		return nil, err
	}

	var titles []domain.SavedTitle
	switch collection {
	case domain.CollectionFavorites:
		rows, err := r.queries.ListProfileFavorites(ctx, parsedProfileID)
		if err != nil {
			return nil, fmt.Errorf("list profile favorites: %w", err)
		}
		titles = make([]domain.SavedTitle, 0, len(rows))
		for _, row := range rows {
			titles = append(titles, domain.SavedTitle{
				ID: row.ID, Title: row.Title, Type: row.Type, PosterURL: textPointer(row.PosterUrl), SavedAt: row.SavedAt.Time,
			})
		}
	case domain.CollectionWatchlist:
		rows, err := r.queries.ListProfileWatchlist(ctx, parsedProfileID)
		if err != nil {
			return nil, fmt.Errorf("list profile watchlist: %w", err)
		}
		titles = make([]domain.SavedTitle, 0, len(rows))
		for _, row := range rows {
			titles = append(titles, domain.SavedTitle{
				ID: row.ID, Title: row.Title, Type: row.Type, PosterURL: textPointer(row.PosterUrl), SavedAt: row.SavedAt.Time,
			})
		}
	default:
		return nil, domain.ErrInvalidInput
	}
	return titles, nil
}

func (r *CollectionRepository) Add(
	ctx context.Context,
	userID, profileID, titleID string,
	collection domain.Collection,
) (bool, error) {
	parsedUserID, parsedProfileID, parsedTitleID, err := parseCollectionTitleIDs(userID, profileID, titleID)
	if err != nil {
		return false, err
	}
	if err := r.ensureProfile(ctx, parsedUserID, parsedProfileID); err != nil {
		return false, err
	}
	activeTitle, err := r.queries.ActiveCatalogTitleExists(ctx, parsedTitleID)
	if err != nil {
		return false, fmt.Errorf("check active catalog title: %w", err)
	}
	if !activeTitle {
		return false, domain.ErrTitleNotFound
	}

	var rowsAffected int64
	switch collection {
	case domain.CollectionFavorites:
		rowsAffected, err = r.queries.AddProfileFavorite(ctx, db.AddProfileFavoriteParams{
			ProfileID: parsedProfileID,
			TitleID:   parsedTitleID,
			UserID:    parsedUserID,
		})
	case domain.CollectionWatchlist:
		rowsAffected, err = r.queries.AddProfileWatchlist(ctx, db.AddProfileWatchlistParams{
			ProfileID: parsedProfileID,
			TitleID:   parsedTitleID,
			UserID:    parsedUserID,
		})
	default:
		return false, domain.ErrInvalidInput
	}
	if err != nil {
		return false, fmt.Errorf("add title to profile collection: %w", err)
	}
	return rowsAffected > 0, nil
}

func (r *CollectionRepository) Remove(
	ctx context.Context,
	userID, profileID, titleID string,
	collection domain.Collection,
) error {
	parsedUserID, parsedProfileID, parsedTitleID, err := parseCollectionTitleIDs(userID, profileID, titleID)
	if err != nil {
		return err
	}
	if err := r.ensureProfile(ctx, parsedUserID, parsedProfileID); err != nil {
		return err
	}

	switch collection {
	case domain.CollectionFavorites:
		err = r.queries.RemoveProfileFavorite(ctx, db.RemoveProfileFavoriteParams{
			ProfileID: parsedProfileID,
			TitleID:   parsedTitleID,
		})
	case domain.CollectionWatchlist:
		err = r.queries.RemoveProfileWatchlist(ctx, db.RemoveProfileWatchlistParams{
			ProfileID: parsedProfileID,
			TitleID:   parsedTitleID,
		})
	default:
		return domain.ErrInvalidInput
	}
	if err != nil {
		return fmt.Errorf("remove title from profile collection: %w", err)
	}
	return nil
}

func (r *CollectionRepository) ensureProfile(ctx context.Context, userID, profileID pgtype.UUID) error {
	exists, err := r.queries.ProfileBelongsToUser(ctx, db.ProfileBelongsToUserParams{
		ProfileID: profileID,
		UserID:    userID,
	})
	if err != nil {
		return fmt.Errorf("check profile ownership: %w", err)
	}
	if !exists {
		return domain.ErrProfileNotFound
	}
	return nil
}

func parseCollectionIDs(userID, profileID string) (pgtype.UUID, pgtype.UUID, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, domain.ErrInvalidInput
	}
	parsedProfileID, err := parseUUID(profileID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, domain.ErrInvalidInput
	}
	return parsedUserID, parsedProfileID, nil
}

func parseCollectionTitleIDs(userID, profileID, titleID string) (pgtype.UUID, pgtype.UUID, pgtype.UUID, error) {
	parsedUserID, parsedProfileID, err := parseCollectionIDs(userID, profileID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, pgtype.UUID{}, err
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

func textPointer(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}
