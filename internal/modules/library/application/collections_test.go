package application

import (
	"context"
	"errors"
	"testing"

	"github.com/goodaarzii/Cinama/internal/modules/library/domain"
)

type collectionRepositoryStub struct {
	userID     string
	profileID  string
	titleID    string
	collection domain.Collection
	added      bool
	err        error
	calls      int
}

func (s *collectionRepositoryStub) List(
	_ context.Context,
	userID, profileID string,
	collection domain.Collection,
) ([]domain.SavedTitle, error) {
	s.calls++
	s.userID, s.profileID, s.collection = userID, profileID, collection
	return []domain.SavedTitle{}, s.err
}

func (s *collectionRepositoryStub) Add(
	_ context.Context,
	userID, profileID, titleID string,
	collection domain.Collection,
) (bool, error) {
	s.calls++
	s.userID, s.profileID, s.titleID, s.collection = userID, profileID, titleID, collection
	return s.added, s.err
}

func (s *collectionRepositoryStub) Remove(
	_ context.Context,
	userID, profileID, titleID string,
	collection domain.Collection,
) error {
	s.calls++
	s.userID, s.profileID, s.titleID, s.collection = userID, profileID, titleID, collection
	return s.err
}

func TestAddToCollectionTrimsIdentifiersAndKeepsDuplicateIdempotent(t *testing.T) {
	repository := &collectionRepositoryStub{added: false}
	useCase := NewAddToCollectionUseCase(repository)

	added, err := useCase.Execute(context.Background(), " user-1 ", " profile-1 ", " title-1 ", domain.CollectionWatchlist)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if added {
		t.Fatal("added = true for an existing collection entry")
	}
	if repository.userID != "user-1" || repository.profileID != "profile-1" || repository.titleID != "title-1" {
		t.Fatalf("repository identifiers = %q, %q, %q", repository.userID, repository.profileID, repository.titleID)
	}
	if repository.collection != domain.CollectionWatchlist {
		t.Fatalf("collection = %q, want watchlist", repository.collection)
	}
}

func TestCollectionUseCasesRejectInvalidInputBeforeRepository(t *testing.T) {
	repository := &collectionRepositoryStub{}
	list := NewListCollectionUseCase(repository)
	add := NewAddToCollectionUseCase(repository)
	remove := NewRemoveFromCollectionUseCase(repository)

	tests := []struct {
		name string
		run  func() error
	}{
		{name: "missing account", run: func() error {
			_, err := list.Execute(context.Background(), " ", "profile-1", domain.CollectionFavorites)
			return err
		}},
		{name: "missing profile", run: func() error {
			_, err := list.Execute(context.Background(), "user-1", " ", domain.CollectionFavorites)
			return err
		}},
		{name: "invalid collection", run: func() error { _, err := list.Execute(context.Background(), "user-1", "profile-1", "other"); return err }},
		{name: "missing title on add", run: func() error {
			_, err := add.Execute(context.Background(), "user-1", "profile-1", " ", domain.CollectionFavorites)
			return err
		}},
		{name: "invalid collection on remove", run: func() error { return remove.Execute(context.Background(), "user-1", "profile-1", "title-1", "other") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.run(); !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("error = %v, want ErrInvalidInput", err)
			}
		})
	}
	if repository.calls != 0 {
		t.Fatalf("repository calls = %d, want 0 for invalid inputs", repository.calls)
	}
}
