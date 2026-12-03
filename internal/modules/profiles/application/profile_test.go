package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
)

type profileTestRepository struct {
	userID       string
	profileID    string
	name         string
	createCalls  int
	updateCalls  int
	getCalls     int
	deleteCalls  int
	listCalls    int
	profileError error
}

func (r *profileTestRepository) ListByUserID(
	_ context.Context,
	userID string,
) ([]domain.Profile, error) {
	r.listCalls++
	r.userID = userID
	return []domain.Profile{}, nil
}

func (r *profileTestRepository) GetByID(
	_ context.Context,
	userID string,
	profileID string,
) (domain.Profile, error) {
	r.getCalls++
	r.userID = userID
	r.profileID = profileID
	if r.profileError != nil {
		return domain.Profile{}, r.profileError
	}
	return domain.Profile{ID: profileID, UserID: userID, Name: "Family"}, nil
}

func (r *profileTestRepository) Create(
	_ context.Context,
	userID string,
	name string,
) (domain.Profile, error) {
	r.createCalls++
	r.userID = userID
	r.name = name
	return domain.Profile{UserID: userID, Name: name}, nil
}

func (r *profileTestRepository) Update(
	_ context.Context,
	userID string,
	profileID string,
	name string,
) (domain.Profile, error) {
	r.updateCalls++
	r.userID = userID
	r.profileID = profileID
	r.name = name
	return domain.Profile{ID: profileID, UserID: userID, Name: name}, nil
}

func (r *profileTestRepository) Delete(
	_ context.Context,
	userID string,
	profileID string,
) error {
	r.deleteCalls++
	r.userID = userID
	r.profileID = profileID
	return r.profileError
}

func TestCreateProfileNormalizesNameAndUsesAccountID(t *testing.T) {
	repository := &profileTestRepository{}
	useCase := NewCreateProfileUseCase(repository)

	profile, err := useCase.Execute(context.Background(), "account-1", "  Family  ")
	if err != nil {
		t.Fatalf("CreateProfile returned an error: %v", err)
	}
	if profile.Name != "Family" || repository.name != "Family" {
		t.Fatalf("profile name = %q, repository name = %q, want %q", profile.Name, repository.name, "Family")
	}
	if repository.userID != "account-1" {
		t.Fatalf("repository account ID = %q, want %q", repository.userID, "account-1")
	}
}

func TestCreateProfileRejectsInvalidNamesBeforePersistence(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{name: "blank", value: "   "},
		{name: "too long", value: strings.Repeat("a", 51)},
		{name: "invalid UTF-8", value: string([]byte{0xff})},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &profileTestRepository{}
			useCase := NewCreateProfileUseCase(repository)

			_, err := useCase.Execute(context.Background(), "account-1", test.value)
			if !errors.Is(err, domain.ErrInvalidProfileName) {
				t.Fatalf("CreateProfile error = %v, want %v", err, domain.ErrInvalidProfileName)
			}
			if repository.createCalls != 0 {
				t.Fatal("profile repository was called for an invalid name")
			}
		})
	}
}

func TestGetProfileScopesLookupToAccountAndProfile(t *testing.T) {
	repository := &profileTestRepository{}
	useCase := NewGetProfileUseCase(repository)

	_, err := useCase.Execute(context.Background(), "account-1", "profile-1")
	if err != nil {
		t.Fatalf("GetProfile returned an error: %v", err)
	}
	if repository.userID != "account-1" || repository.profileID != "profile-1" {
		t.Fatalf("lookup scope = (%q, %q), want (%q, %q)", repository.userID, repository.profileID, "account-1", "profile-1")
	}
}

func TestUpdateProfileNormalizesNameAndScopesUpdate(t *testing.T) {
	repository := &profileTestRepository{}
	useCase := NewUpdateProfileUseCase(repository)

	_, err := useCase.Execute(context.Background(), "account-1", "profile-1", "  Kids  ")
	if err != nil {
		t.Fatalf("UpdateProfile returned an error: %v", err)
	}
	if repository.userID != "account-1" || repository.profileID != "profile-1" || repository.name != "Kids" {
		t.Fatalf("update arguments = (%q, %q, %q), want (%q, %q, %q)",
			repository.userID,
			repository.profileID,
			repository.name,
			"account-1",
			"profile-1",
			"Kids",
		)
	}
}
