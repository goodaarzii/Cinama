package application

import (
	"context"
	"errors"
	"testing"

	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type accountTestRepository struct {
	user             domain.User
	updatedEmail     string
	updatedPassword  string
	updateEmailError error
	getByIDError     error
}

func (r *accountTestRepository) Create(context.Context, string, string) (domain.User, error) {
	return domain.User{}, nil
}

func (r *accountTestRepository) GetByEmail(context.Context, string) (domain.User, error) {
	return domain.User{}, nil
}

func (r *accountTestRepository) GetByID(context.Context, string) (domain.User, error) {
	if r.getByIDError != nil {
		return domain.User{}, r.getByIDError
	}
	return r.user, nil
}

func (r *accountTestRepository) GetRoleByID(context.Context, string) (domain.Role, error) {
	return r.user.Role, nil
}

func (r *accountTestRepository) UpdateEmail(
	_ context.Context,
	_ string,
	email string,
) (domain.User, error) {
	if r.updateEmailError != nil {
		return domain.User{}, r.updateEmailError
	}
	r.updatedEmail = email
	r.user.Email = email
	return r.user, nil
}

func (r *accountTestRepository) UpdatePassword(
	_ context.Context,
	_ string,
	passwordHash string,
) error {
	r.updatedPassword = passwordHash
	return nil
}

type accountTestHasher struct{}

func (accountTestHasher) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}

func (accountTestHasher) Verify(password, encodedHash string) error {
	if encodedHash != "hashed:"+password {
		return errors.New("password mismatch")
	}
	return nil
}

func TestUpdateEmailNormalizesEmail(t *testing.T) {
	repository := &accountTestRepository{user: domain.User{ID: "user-1"}}
	useCase := NewUpdateEmailUseCase(repository)

	user, err := useCase.Execute(context.Background(), "user-1", "  New.User@Example.COM  ")
	if err != nil {
		t.Fatalf("UpdateEmail returned an error: %v", err)
	}
	if repository.updatedEmail != "new.user@example.com" {
		t.Fatalf("updated email = %q, want %q", repository.updatedEmail, "new.user@example.com")
	}
	if user.Email != repository.updatedEmail {
		t.Fatalf("returned email = %q, want %q", user.Email, repository.updatedEmail)
	}
}

func TestUpdateEmailRejectsInvalidEmail(t *testing.T) {
	repository := &accountTestRepository{}
	useCase := NewUpdateEmailUseCase(repository)

	_, err := useCase.Execute(context.Background(), "user-1", "not-an-email")
	if !errors.Is(err, domain.ErrInvalidEmail) {
		t.Fatalf("UpdateEmail error = %v, want %v", err, domain.ErrInvalidEmail)
	}
	if repository.updatedEmail != "" {
		t.Fatalf("invalid email was persisted as %q", repository.updatedEmail)
	}
}

func TestUpdateEmailReturnsDuplicateEmailError(t *testing.T) {
	repository := &accountTestRepository{
		updateEmailError: domain.ErrEmailAlreadyExists,
	}
	useCase := NewUpdateEmailUseCase(repository)

	_, err := useCase.Execute(context.Background(), "user-1", "existing@example.com")
	if !errors.Is(err, domain.ErrEmailAlreadyExists) {
		t.Fatalf("UpdateEmail error = %v, want %v", err, domain.ErrEmailAlreadyExists)
	}
	if repository.updatedEmail != "" {
		t.Fatalf("duplicate email was recorded as updated: %q", repository.updatedEmail)
	}
}

func TestChangePasswordVerifiesAndStoresNewHash(t *testing.T) {
	repository := &accountTestRepository{
		user: domain.User{ID: "user-1", PasswordHash: "hashed:current-password"},
	}
	useCase := NewChangePasswordUseCase(repository, accountTestHasher{})

	err := useCase.Execute(context.Background(), "user-1", ChangePasswordInput{
		CurrentPassword: "current-password",
		NewPassword:     "new-password-123",
	})
	if err != nil {
		t.Fatalf("ChangePassword returned an error: %v", err)
	}
	if repository.updatedPassword != "hashed:new-password-123" {
		t.Fatalf("stored password hash = %q, want the hash of the new password", repository.updatedPassword)
	}
}

func TestChangePasswordRejectsIncorrectCurrentPassword(t *testing.T) {
	repository := &accountTestRepository{
		user: domain.User{ID: "user-1", PasswordHash: "hashed:current-password"},
	}
	useCase := NewChangePasswordUseCase(repository, accountTestHasher{})

	err := useCase.Execute(context.Background(), "user-1", ChangePasswordInput{
		CurrentPassword: "incorrect-password",
		NewPassword:     "new-password-123",
	})
	if !errors.Is(err, domain.ErrInvalidCurrentPassword) {
		t.Fatalf("ChangePassword error = %v, want %v", err, domain.ErrInvalidCurrentPassword)
	}
	if repository.updatedPassword != "" {
		t.Fatal("password was updated despite an incorrect current password")
	}
}

func TestChangePasswordRejectsWeakNewPassword(t *testing.T) {
	repository := &accountTestRepository{
		user: domain.User{ID: "user-1", PasswordHash: "hashed:current-password"},
	}
	useCase := NewChangePasswordUseCase(repository, accountTestHasher{})

	err := useCase.Execute(context.Background(), "user-1", ChangePasswordInput{
		CurrentPassword: "current-password",
		NewPassword:     "short",
	})
	if !errors.Is(err, domain.ErrInvalidPassword) {
		t.Fatalf("ChangePassword error = %v, want %v", err, domain.ErrInvalidPassword)
	}
	if repository.updatedPassword != "" {
		t.Fatal("password was updated despite an invalid new password")
	}
}
