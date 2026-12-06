package application

import (
	"context"
	"strings"

	"github.com/goodaarzii/Cinama/internal/modules/playback/domain"
)

type StartSessionUseCase struct {
	profiles     ProfileOwnership
	entitlements EntitlementChecker
	sessions     PlaybackRepository
}

func NewStartSessionUseCase(
	profiles ProfileOwnership,
	entitlements EntitlementChecker,
	sessions PlaybackRepository,
) *StartSessionUseCase {
	return &StartSessionUseCase{profiles: profiles, entitlements: entitlements, sessions: sessions}
}

func (uc *StartSessionUseCase) Execute(
	ctx context.Context,
	userID, profileID string,
	contentType domain.ContentType,
	contentID string,
) (domain.Session, error) {
	userID = strings.TrimSpace(userID)
	profileID = strings.TrimSpace(profileID)
	contentID = strings.TrimSpace(contentID)
	if userID == "" || profileID == "" || contentID == "" ||
		(contentType != domain.ContentTypeMovie && contentType != domain.ContentTypeEpisode) {
		return domain.Session{}, domain.ErrInvalidInput
	}
	if err := uc.profiles.CheckProfileOwnership(ctx, userID, profileID); err != nil {
		return domain.Session{}, err
	}
	allowed, err := uc.entitlements.Execute(ctx, userID)
	if err != nil {
		return domain.Session{}, err
	}
	if !allowed {
		return domain.Session{}, domain.ErrNotEntitled
	}
	return uc.sessions.Start(ctx, userID, profileID, contentType, contentID)
}

type StopSessionUseCase struct {
	sessions PlaybackRepository
}

func NewStopSessionUseCase(sessions PlaybackRepository) *StopSessionUseCase {
	return &StopSessionUseCase{sessions: sessions}
}

func (uc *StopSessionUseCase) Execute(ctx context.Context, userID, sessionID string) error {
	userID = strings.TrimSpace(userID)
	sessionID = strings.TrimSpace(sessionID)
	if userID == "" || sessionID == "" {
		return domain.ErrInvalidInput
	}
	return uc.sessions.Stop(ctx, userID, sessionID)
}
