package application

import (
	"context"
	"errors"
	"testing"

	"github.com/goodaarzii/Cinama/internal/modules/playback/domain"
)

type profileOwnershipStub struct {
	userID    string
	profileID string
	err       error
	calls     int
}

func (s *profileOwnershipStub) CheckProfileOwnership(_ context.Context, userID, profileID string) error {
	s.calls++
	s.userID = userID
	s.profileID = profileID
	return s.err
}

type entitlementCheckerStub struct {
	userID  string
	allowed bool
	err     error
	calls   int
}

func (s *entitlementCheckerStub) Execute(_ context.Context, userID string) (bool, error) {
	s.calls++
	s.userID = userID
	return s.allowed, s.err
}

type playbackRepositoryStub struct {
	userID      string
	profileID   string
	contentType domain.ContentType
	contentID   string
	session     domain.Session
	stopUserID  string
	stopID      string
	startCalls  int
	stopCalls   int
	err         error
}

func (s *playbackRepositoryStub) Start(
	_ context.Context,
	userID, profileID string,
	contentType domain.ContentType,
	contentID string,
) (domain.Session, error) {
	s.startCalls++
	s.userID = userID
	s.profileID = profileID
	s.contentType = contentType
	s.contentID = contentID
	return s.session, s.err
}

func (s *playbackRepositoryStub) Stop(_ context.Context, userID, sessionID string) error {
	s.stopCalls++
	s.stopUserID = userID
	s.stopID = sessionID
	return s.err
}

func TestStartSessionChecksOwnershipAndEntitlementBeforeCreating(t *testing.T) {
	profiles := &profileOwnershipStub{}
	entitlements := &entitlementCheckerStub{allowed: true}
	repository := &playbackRepositoryStub{session: domain.Session{
		ID:          "session-id",
		ProfileID:   "profile-id",
		ContentType: domain.ContentTypeMovie,
		ContentID:   "movie-id",
		StreamURL:   "https://media.example/movie/master.m3u8",
	}}
	useCase := NewStartSessionUseCase(profiles, entitlements, repository)

	session, err := useCase.Execute(context.Background(), " account-id ", " profile-id ", domain.ContentTypeMovie, " movie-id ")
	if err != nil {
		t.Fatalf("StartSession returned an error: %v", err)
	}
	if profiles.calls != 1 || profiles.userID != "account-id" || profiles.profileID != "profile-id" {
		t.Fatalf("profile ownership check = %+v", profiles)
	}
	if entitlements.calls != 1 || entitlements.userID != "account-id" {
		t.Fatalf("entitlement check = %+v", entitlements)
	}
	if repository.startCalls != 1 || repository.userID != "account-id" || repository.profileID != "profile-id" ||
		repository.contentType != domain.ContentTypeMovie || repository.contentID != "movie-id" || session.StreamURL == "" {
		t.Fatalf("start args = %+v, session = %+v", repository, session)
	}
}

func TestStartSessionRejectsMissingEntitlementBeforeCreating(t *testing.T) {
	profiles := &profileOwnershipStub{}
	entitlements := &entitlementCheckerStub{}
	repository := &playbackRepositoryStub{}
	useCase := NewStartSessionUseCase(profiles, entitlements, repository)

	_, err := useCase.Execute(context.Background(), "account-id", "profile-id", domain.ContentTypeEpisode, "episode-id")
	if !errors.Is(err, domain.ErrNotEntitled) {
		t.Fatalf("StartSession error = %v, want %v", err, domain.ErrNotEntitled)
	}
	if repository.startCalls != 0 {
		t.Fatal("playback session was created without entitlement")
	}
}

func TestStartSessionRejectsUnownedProfileBeforeEntitlementCheck(t *testing.T) {
	profiles := &profileOwnershipStub{err: domain.ErrProfileNotFound}
	entitlements := &entitlementCheckerStub{allowed: true}
	repository := &playbackRepositoryStub{}
	useCase := NewStartSessionUseCase(profiles, entitlements, repository)

	_, err := useCase.Execute(context.Background(), "account-id", "other-profile", domain.ContentTypeMovie, "movie-id")
	if !errors.Is(err, domain.ErrProfileNotFound) {
		t.Fatalf("StartSession error = %v, want %v", err, domain.ErrProfileNotFound)
	}
	if entitlements.calls != 0 || repository.startCalls != 0 {
		t.Fatal("ownership failure should stop playback authorization")
	}
}

func TestStartSessionRejectsInvalidContentTypeBeforeDependencies(t *testing.T) {
	profiles := &profileOwnershipStub{}
	entitlements := &entitlementCheckerStub{allowed: true}
	repository := &playbackRepositoryStub{}
	useCase := NewStartSessionUseCase(profiles, entitlements, repository)

	_, err := useCase.Execute(context.Background(), "account-id", "profile-id", "series", "series-id")
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("StartSession error = %v, want %v", err, domain.ErrInvalidInput)
	}
	if profiles.calls != 0 || entitlements.calls != 0 || repository.startCalls != 0 {
		t.Fatal("dependencies were called with an invalid content type")
	}
}

func TestStopSessionUsesAuthenticatedAccountID(t *testing.T) {
	repository := &playbackRepositoryStub{}
	useCase := NewStopSessionUseCase(repository)
	if err := useCase.Execute(context.Background(), " account-id ", " session-id "); err != nil {
		t.Fatalf("StopSession returned an error: %v", err)
	}
	if repository.stopCalls != 1 || repository.stopUserID != "account-id" || repository.stopID != "session-id" {
		t.Fatalf("stop args = %+v", repository)
	}
}
