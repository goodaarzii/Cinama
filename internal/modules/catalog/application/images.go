package application

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type CreateCatalogImageInput struct {
	ImageType   string
	URL         string
	AltText     string
	Attribution string
	SourceURL   string
	License     string
	SortOrder   int32
	IsPrimary   bool
}

type UpdateCatalogImageInput struct {
	URL         PatchField[string]
	AltText     PatchField[string]
	Attribution PatchField[string]
	SourceURL   PatchField[string]
	License     PatchField[string]
	SortOrder   PatchField[int32]
	IsPrimary   PatchField[bool]
}

type CatalogImageRepository interface {
	ListImages(context.Context, domain.ImageOwnerType, string) ([]domain.CatalogImage, error)
	CreateImage(context.Context, domain.ImageOwnerType, string, CreateCatalogImageInput) (domain.CatalogImage, error)
	UpdateImage(context.Context, string, UpdateCatalogImageInput) (domain.CatalogImage, error)
	DeleteImage(context.Context, string) error
}

type ListCatalogImagesUseCase struct{ images CatalogImageRepository }

func NewListCatalogImagesUseCase(images CatalogImageRepository) *ListCatalogImagesUseCase {
	return &ListCatalogImagesUseCase{images: images}
}

func (uc *ListCatalogImagesUseCase) Execute(ctx context.Context, ownerType domain.ImageOwnerType, ownerID string) ([]domain.CatalogImage, error) {
	if !validImageOwner(ownerType) || strings.TrimSpace(ownerID) == "" {
		return nil, domain.ErrImageOwnerNotFound
	}
	return uc.images.ListImages(ctx, ownerType, ownerID)
}

type CreateCatalogImageUseCase struct{ images CatalogImageRepository }

func NewCreateCatalogImageUseCase(images CatalogImageRepository) *CreateCatalogImageUseCase {
	return &CreateCatalogImageUseCase{images: images}
}

func (uc *CreateCatalogImageUseCase) Execute(ctx context.Context, ownerType domain.ImageOwnerType, ownerID string, input CreateCatalogImageInput) (domain.CatalogImage, error) {
	if !validImageOwner(ownerType) || strings.TrimSpace(ownerID) == "" {
		return domain.CatalogImage{}, domain.ErrImageOwnerNotFound
	}
	input.ImageType = strings.ToLower(strings.TrimSpace(input.ImageType))
	input.URL = strings.TrimSpace(input.URL)
	input.AltText = strings.TrimSpace(input.AltText)
	input.Attribution = strings.TrimSpace(input.Attribution)
	input.SourceURL = strings.TrimSpace(input.SourceURL)
	input.License = strings.TrimSpace(input.License)
	url, err := normalizeURL(&input.URL)
	if err != nil || url == nil || !validImageType(ownerType, input.ImageType) ||
		!validOptionalImageText(input.AltText, 255) || !validOptionalImageText(input.Attribution, 500) ||
		!validOptionalImageText(input.License, 128) || input.SortOrder < 0 {
		return domain.CatalogImage{}, domain.ErrInvalidInput
	}
	input.URL = *url
	if input.SourceURL != "" {
		sourceURL, err := normalizeURL(&input.SourceURL)
		if err != nil || sourceURL == nil {
			return domain.CatalogImage{}, domain.ErrInvalidInput
		}
		input.SourceURL = *sourceURL
	}
	return uc.images.CreateImage(ctx, ownerType, strings.TrimSpace(ownerID), input)
}

type UpdateCatalogImageUseCase struct{ images CatalogImageRepository }

func NewUpdateCatalogImageUseCase(images CatalogImageRepository) *UpdateCatalogImageUseCase {
	return &UpdateCatalogImageUseCase{images: images}
}

func (uc *UpdateCatalogImageUseCase) Execute(ctx context.Context, id string, input UpdateCatalogImageInput) (domain.CatalogImage, error) {
	if !input.URL.Set && !input.AltText.Set && !input.Attribution.Set && !input.SourceURL.Set &&
		!input.License.Set && !input.SortOrder.Set && !input.IsPrimary.Set {
		return domain.CatalogImage{}, domain.ErrInvalidInput
	}
	var err error
	input.URL, err = normalizeRequiredURLPatch(input.URL)
	if err != nil {
		return domain.CatalogImage{}, err
	}
	input.AltText, err = normalizeImageTextPatch(input.AltText, 255)
	if err != nil {
		return domain.CatalogImage{}, err
	}
	input.Attribution, err = normalizeImageTextPatch(input.Attribution, 500)
	if err != nil {
		return domain.CatalogImage{}, err
	}
	input.SourceURL, err = normalizeURLPatch(input.SourceURL)
	if err != nil {
		return domain.CatalogImage{}, err
	}
	input.License, err = normalizeImageTextPatch(input.License, 128)
	if err != nil {
		return domain.CatalogImage{}, err
	}
	if input.SortOrder.Set && (input.SortOrder.Value == nil || *input.SortOrder.Value < 0) {
		return domain.CatalogImage{}, domain.ErrInvalidInput
	}
	if input.IsPrimary.Set && input.IsPrimary.Value == nil {
		return domain.CatalogImage{}, domain.ErrInvalidInput
	}
	return uc.images.UpdateImage(ctx, strings.TrimSpace(id), input)
}

type DeleteCatalogImageUseCase struct{ images CatalogImageRepository }

func NewDeleteCatalogImageUseCase(images CatalogImageRepository) *DeleteCatalogImageUseCase {
	return &DeleteCatalogImageUseCase{images: images}
}

func (uc *DeleteCatalogImageUseCase) Execute(ctx context.Context, id string) error {
	return uc.images.DeleteImage(ctx, strings.TrimSpace(id))
}

func validImageOwner(ownerType domain.ImageOwnerType) bool {
	switch ownerType {
	case domain.ImageOwnerTitle, domain.ImageOwnerPerson, domain.ImageOwnerSeason, domain.ImageOwnerEpisode:
		return true
	default:
		return false
	}
}

func validImageType(ownerType domain.ImageOwnerType, imageType string) bool {
	switch ownerType {
	case domain.ImageOwnerTitle:
		return imageType == "poster" || imageType == "backdrop" || imageType == "still" || imageType == "logo" || imageType == "other"
	case domain.ImageOwnerPerson:
		return imageType == "profile" || imageType == "other"
	case domain.ImageOwnerSeason:
		return imageType == "poster" || imageType == "backdrop" || imageType == "still" || imageType == "other"
	case domain.ImageOwnerEpisode:
		return imageType == "poster" || imageType == "still" || imageType == "other"
	default:
		return false
	}
}

func validOptionalImageText(value string, maxLength int) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) <= maxLength
}

func normalizeRequiredURLPatch(input PatchField[string]) (PatchField[string], error) {
	if !input.Set {
		return input, nil
	}
	if input.Value == nil {
		return PatchField[string]{}, domain.ErrInvalidInput
	}
	value := strings.TrimSpace(*input.Value)
	url, err := normalizeURL(&value)
	if err != nil || url == nil {
		return PatchField[string]{}, domain.ErrInvalidInput
	}
	input.Value = url
	return input, nil
}

func normalizeImageTextPatch(input PatchField[string], maxLength int) (PatchField[string], error) {
	if !input.Set {
		return input, nil
	}
	if input.Value == nil {
		return PatchField[string]{}, domain.ErrInvalidInput
	}
	value := strings.TrimSpace(*input.Value)
	if !validOptionalImageText(value, maxLength) {
		return PatchField[string]{}, domain.ErrInvalidInput
	}
	input.Value = &value
	return input, nil
}
