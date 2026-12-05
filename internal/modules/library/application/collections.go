package application

import (
	"context"
	"strings"

	"github.com/goodaarzii/Cinama/internal/modules/library/domain"
)

type ListCollectionUseCase struct {
	collections CollectionRepository
}

func NewListCollectionUseCase(collections CollectionRepository) *ListCollectionUseCase {
	return &ListCollectionUseCase{collections: collections}
}

func (uc *ListCollectionUseCase) Execute(
	ctx context.Context,
	userID, profileID string,
	collection domain.Collection,
) ([]domain.SavedTitle, error) {
	if err := validateCollectionInput(userID, profileID, "", collection, false); err != nil {
		return nil, err
	}
	return uc.collections.List(ctx, strings.TrimSpace(userID), strings.TrimSpace(profileID), collection)
}

type AddToCollectionUseCase struct {
	collections CollectionRepository
}

func NewAddToCollectionUseCase(collections CollectionRepository) *AddToCollectionUseCase {
	return &AddToCollectionUseCase{collections: collections}
}

func (uc *AddToCollectionUseCase) Execute(
	ctx context.Context,
	userID, profileID, titleID string,
	collection domain.Collection,
) (bool, error) {
	if err := validateCollectionInput(userID, profileID, titleID, collection, true); err != nil {
		return false, err
	}
	return uc.collections.Add(
		ctx,
		strings.TrimSpace(userID),
		strings.TrimSpace(profileID),
		strings.TrimSpace(titleID),
		collection,
	)
}

type RemoveFromCollectionUseCase struct {
	collections CollectionRepository
}

func NewRemoveFromCollectionUseCase(collections CollectionRepository) *RemoveFromCollectionUseCase {
	return &RemoveFromCollectionUseCase{collections: collections}
}

func (uc *RemoveFromCollectionUseCase) Execute(
	ctx context.Context,
	userID, profileID, titleID string,
	collection domain.Collection,
) error {
	if err := validateCollectionInput(userID, profileID, titleID, collection, true); err != nil {
		return err
	}
	return uc.collections.Remove(
		ctx,
		strings.TrimSpace(userID),
		strings.TrimSpace(profileID),
		strings.TrimSpace(titleID),
		collection,
	)
}

func validateCollectionInput(userID, profileID, titleID string, collection domain.Collection, requireTitle bool) error {
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(profileID) == "" ||
		(requireTitle && strings.TrimSpace(titleID) == "") {
		return domain.ErrInvalidInput
	}
	if collection != domain.CollectionFavorites && collection != domain.CollectionWatchlist {
		return domain.ErrInvalidInput
	}
	return nil
}
