package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/goodaarzii/Cinama/internal/modules/playback/domain"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type PlaybackRepository struct {
	queries *db.Queries
}

func NewPlaybackRepository(queries *db.Queries) *PlaybackRepository {
	return &PlaybackRepository{queries: queries}
}

func (r *PlaybackRepository) Start(
	ctx context.Context,
	userID, profileID string,
	contentType domain.ContentType,
	contentID string,
) (domain.Session, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return domain.Session{}, domain.ErrInvalidInput
	}
	parsedProfileID, err := parseUUID(profileID)
	if err != nil {
		return domain.Session{}, domain.ErrProfileNotFound
	}
	parsedContentID, err := parseUUID(contentID)
	if err != nil {
		return domain.Session{}, domain.ErrContentNotFound
	}
	row, err := r.queries.StartPlaybackSession(ctx, db.StartPlaybackSessionParams{
		ContentType: string(contentType),
		ContentID:   parsedContentID,
		UserID:      parsedUserID,
		ProfileID:   parsedProfileID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Session{}, domain.ErrContentNotFound
		}
		return domain.Session{}, fmt.Errorf("start playback session: %w", err)
	}
	return domain.Session{
		ID:          row.ID,
		UserID:      userID,
		ProfileID:   profileID,
		ContentID:   contentID,
		ContentType: contentType,
		StreamURL:   row.StreamUrl.String,
		StartedAt:   row.StartedAt.Time,
	}, nil
}

func (r *PlaybackRepository) Stop(ctx context.Context, userID, sessionID string) error {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	parsedSessionID, err := parseUUID(sessionID)
	if err != nil {
		return domain.ErrSessionNotFound
	}
	if _, err := r.queries.StopPlaybackSession(ctx, db.StopPlaybackSessionParams{
		ID:     parsedSessionID,
		UserID: parsedUserID,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrSessionNotFound
		}
		return fmt.Errorf("stop playback session: %w", err)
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
