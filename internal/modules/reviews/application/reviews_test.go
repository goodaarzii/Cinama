package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/goodaarzii/Cinama/internal/modules/reviews/domain"
)

type reviewTestRepository struct {
	userID, profileID, titleID, body                 string
	rating                                           int32
	page, pageSize                                   int32
	offset                                           int64
	listCalls, createCalls, updateCalls, deleteCalls int
}

func (r *reviewTestRepository) List(_ context.Context, titleID string, page, pageSize int32, offset int64) (domain.ReviewList, error) {
	r.listCalls++
	r.titleID, r.page, r.pageSize, r.offset = titleID, page, pageSize, offset
	return domain.ReviewList{}, nil
}

func (r *reviewTestRepository) GetOwn(_ context.Context, userID, profileID, titleID string) (domain.Review, error) {
	r.userID, r.profileID, r.titleID = userID, profileID, titleID
	return domain.Review{}, nil
}

func (r *reviewTestRepository) Create(_ context.Context, userID, profileID, titleID string, rating int32, body string) (domain.Review, error) {
	r.createCalls++
	r.userID, r.profileID, r.titleID, r.rating, r.body = userID, profileID, titleID, rating, body
	return domain.Review{}, nil
}

func (r *reviewTestRepository) Update(_ context.Context, userID, profileID, titleID string, rating int32, body string) (domain.Review, error) {
	r.updateCalls++
	r.userID, r.profileID, r.titleID, r.rating, r.body = userID, profileID, titleID, rating, body
	return domain.Review{}, nil
}

func (r *reviewTestRepository) Delete(_ context.Context, userID, profileID, titleID string) error {
	r.deleteCalls++
	r.userID, r.profileID, r.titleID = userID, profileID, titleID
	return nil
}

func TestListReviewsAppliesDefaultPagination(t *testing.T) {
	repository := &reviewTestRepository{}
	_, err := NewListReviewsUseCase(repository).Execute(context.Background(), " title-id ", 0, 0)
	if err != nil {
		t.Fatalf("ListReviews returned an error: %v", err)
	}
	if repository.titleID != "title-id" || repository.page != 1 || repository.pageSize != DefaultPageSize || repository.offset != 0 {
		t.Fatalf("repository list arguments = (%q, %d, %d, %d)", repository.titleID, repository.page, repository.pageSize, repository.offset)
	}
}

func TestCreateReviewNormalizesInputAndUsesAuthenticatedUser(t *testing.T) {
	repository := &reviewTestRepository{}
	_, err := NewCreateReviewUseCase(repository).Execute(context.Background(), " user-id ", " profile-id ", " title-id ", 5, "  A lovely film.  ")
	if err != nil {
		t.Fatalf("CreateReview returned an error: %v", err)
	}
	if repository.userID != "user-id" || repository.profileID != "profile-id" || repository.titleID != "title-id" || repository.rating != 5 || repository.body != "A lovely film." {
		t.Fatalf("repository create arguments = %+v", repository)
	}
}

func TestGetOwnReviewPassesJWTIdentityAndProfile(t *testing.T) {
	repository := &reviewTestRepository{}
	_, err := NewGetOwnReviewUseCase(repository).Execute(context.Background(), " user-id ", " profile-id ", " title-id ")
	if err != nil {
		t.Fatalf("GetOwnReview returned an error: %v", err)
	}
	if repository.userID != "user-id" || repository.profileID != "profile-id" || repository.titleID != "title-id" {
		t.Fatalf("repository get-own arguments = %+v", repository)
	}
}

func TestReviewUseCasesRejectInvalidInputBeforePersistence(t *testing.T) {
	repository := &reviewTestRepository{}
	tooLong := strings.Repeat("a", MaximumBodyLength+1)
	tests := []struct {
		name   string
		rating int32
		body   string
	}{
		{name: "rating too low", rating: 0},
		{name: "rating too high", rating: 6},
		{name: "body too long", rating: 3, body: tooLong},
		{name: "invalid UTF-8", rating: 3, body: string([]byte{0xff})},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewCreateReviewUseCase(repository).Execute(context.Background(), "user", "profile", "title", test.rating, test.body)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("CreateReview error = %v, want %v", err, domain.ErrInvalidInput)
			}
		})
	}
	if repository.createCalls != 0 {
		t.Fatal("repository was called for invalid review input")
	}
}

func TestDeleteReviewUsesAuthenticatedUserAndProfile(t *testing.T) {
	repository := &reviewTestRepository{}
	if err := NewDeleteReviewUseCase(repository).Execute(context.Background(), "user-id", "profile-id", "title-id"); err != nil {
		t.Fatalf("DeleteReview returned an error: %v", err)
	}
	if repository.deleteCalls != 1 || repository.userID != "user-id" || repository.profileID != "profile-id" || repository.titleID != "title-id" {
		t.Fatalf("repository delete arguments = %+v", repository)
	}
}
