package application

import (
	"context"
	"errors"
	"testing"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type catalogImageRepositoryStub struct {
	ownerType domain.ImageOwnerType
	ownerID   string
	create    CreateCatalogImageInput
	update    UpdateCatalogImageInput
	image     domain.CatalogImage
	err       error
	calls     int
}

func (s *catalogImageRepositoryStub) ListImages(context.Context, domain.ImageOwnerType, string) ([]domain.CatalogImage, error) {
	s.calls++
	return []domain.CatalogImage{s.image}, s.err
}

func (s *catalogImageRepositoryStub) CreateImage(_ context.Context, ownerType domain.ImageOwnerType, ownerID string, input CreateCatalogImageInput) (domain.CatalogImage, error) {
	s.calls++
	s.ownerType = ownerType
	s.ownerID = ownerID
	s.create = input
	return s.image, s.err
}

func (s *catalogImageRepositoryStub) UpdateImage(_ context.Context, _ string, input UpdateCatalogImageInput) (domain.CatalogImage, error) {
	s.calls++
	s.update = input
	return s.image, s.err
}

func (s *catalogImageRepositoryStub) DeleteImage(context.Context, string) error {
	s.calls++
	return s.err
}

func TestCreateCatalogImageNormalizesAndStoresAttribution(t *testing.T) {
	repository := &catalogImageRepositoryStub{}
	useCase := NewCreateCatalogImageUseCase(repository)
	image, err := useCase.Execute(context.Background(), domain.ImageOwnerTitle, " title-id ", CreateCatalogImageInput{
		ImageType:   " POSTER ",
		URL:         " https://images.example/poster.jpg ",
		AltText:     " Big Buck Bunny poster ",
		Attribution: " Blender Foundation ",
		SourceURL:   " https://commons.wikimedia.org/file ",
		License:     " CC BY 3.0 ",
		IsPrimary:   true,
	})
	if err != nil {
		t.Fatalf("CreateCatalogImage returned an error: %v", err)
	}
	if repository.calls != 1 || repository.ownerType != domain.ImageOwnerTitle || repository.ownerID != "title-id" {
		t.Fatalf("image owner = %q/%q, calls = %d", repository.ownerType, repository.ownerID, repository.calls)
	}
	if repository.create.ImageType != "poster" || repository.create.URL != "https://images.example/poster.jpg" ||
		repository.create.Attribution != "Blender Foundation" || repository.create.License != "CC BY 3.0" {
		t.Fatalf("normalized image input = %+v", repository.create)
	}
	if image.ID != "" {
		t.Fatalf("unexpected image from stub: %+v", image)
	}
}

func TestCreateCatalogImageRejectsInvalidOwnerSpecificTypeAndURL(t *testing.T) {
	repository := &catalogImageRepositoryStub{}
	useCase := NewCreateCatalogImageUseCase(repository)
	tests := []struct {
		name      string
		ownerType domain.ImageOwnerType
		input     CreateCatalogImageInput
	}{
		{name: "profile image on title", ownerType: domain.ImageOwnerTitle, input: CreateCatalogImageInput{ImageType: "profile", URL: "https://images.example/a.jpg"}},
		{name: "file URL", ownerType: domain.ImageOwnerTitle, input: CreateCatalogImageInput{ImageType: "poster", URL: "file://poster.jpg"}},
		{name: "negative order", ownerType: domain.ImageOwnerTitle, input: CreateCatalogImageInput{ImageType: "poster", URL: "https://images.example/a.jpg", SortOrder: -1}},
		{name: "invalid source URL", ownerType: domain.ImageOwnerPerson, input: CreateCatalogImageInput{ImageType: "profile", URL: "https://images.example/a.jpg", SourceURL: "javascript:alert(1)"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := useCase.Execute(context.Background(), test.ownerType, "owner-id", test.input)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("error = %v, want %v", err, domain.ErrInvalidInput)
			}
		})
	}
	if repository.calls != 0 {
		t.Fatalf("repository calls = %d, want 0 for invalid inputs", repository.calls)
	}
}

func TestUpdateCatalogImageAllowsClearingSourceURL(t *testing.T) {
	repository := &catalogImageRepositoryStub{}
	useCase := NewUpdateCatalogImageUseCase(repository)
	_, err := useCase.Execute(context.Background(), "image-id", UpdateCatalogImageInput{
		SourceURL: PatchField[string]{Set: true},
	})
	if err != nil {
		t.Fatalf("UpdateCatalogImage returned an error: %v", err)
	}
	if repository.calls != 1 || !repository.update.SourceURL.Set || repository.update.SourceURL.Value != nil {
		t.Fatalf("source URL patch = %+v, calls = %d", repository.update.SourceURL, repository.calls)
	}
}

func TestUpdateCatalogImageRejectsInvalidPatch(t *testing.T) {
	repository := &catalogImageRepositoryStub{}
	useCase := NewUpdateCatalogImageUseCase(repository)
	_, err := useCase.Execute(context.Background(), "image-id", UpdateCatalogImageInput{
		URL: PatchField[string]{Set: true, Value: stringValue("javascript:alert(1)")},
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("error = %v, want %v", err, domain.ErrInvalidInput)
	}
	if repository.calls != 0 {
		t.Fatalf("repository calls = %d, want 0 for invalid input", repository.calls)
	}
}

func stringValue(value string) *string { return &value }
