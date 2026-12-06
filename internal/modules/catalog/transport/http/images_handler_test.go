package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type listCatalogImagesUseCaseStub struct {
	ownerType domain.ImageOwnerType
	ownerID   string
	images    []domain.CatalogImage
	err       error
}

func (s *listCatalogImagesUseCaseStub) Execute(_ context.Context, ownerType domain.ImageOwnerType, ownerID string) ([]domain.CatalogImage, error) {
	s.ownerType = ownerType
	s.ownerID = ownerID
	return s.images, s.err
}

type createCatalogImageUseCaseStub struct {
	ownerType domain.ImageOwnerType
	ownerID   string
	input     application.CreateCatalogImageInput
	image     domain.CatalogImage
	err       error
}

func (s *createCatalogImageUseCaseStub) Execute(_ context.Context, ownerType domain.ImageOwnerType, ownerID string, input application.CreateCatalogImageInput) (domain.CatalogImage, error) {
	s.ownerType = ownerType
	s.ownerID = ownerID
	s.input = input
	return s.image, s.err
}

type updateCatalogImageUseCaseStub struct{}

func (updateCatalogImageUseCaseStub) Execute(context.Context, string, application.UpdateCatalogImageInput) (domain.CatalogImage, error) {
	return domain.CatalogImage{}, nil
}

type deleteCatalogImageUseCaseStub struct{}

func (deleteCatalogImageUseCaseStub) Execute(context.Context, string) error { return nil }

func TestListCatalogImagesRouteReturnsImageMetadata(t *testing.T) {
	gin.SetMode(gin.TestMode)
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	useCase := &listCatalogImagesUseCaseStub{images: []domain.CatalogImage{{
		ID:          "image-id",
		OwnerType:   domain.ImageOwnerTitle,
		OwnerID:     "title-id",
		ImageType:   "poster",
		URL:         "https://images.example/poster.jpg",
		AltText:     "Example poster",
		Attribution: "Example creator",
		SourceURL:   "https://images.example/source",
		License:     "CC BY 4.0",
		IsPrimary:   true,
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
	}}}
	router := gin.New()
	RegisterImageRoutes(router.Group("/catalog"), NewImageHandler(useCase))
	request := httptest.NewRequest(http.MethodGet, "/catalog/titles/title-id/images", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusOK, response.Body.String())
	}
	if useCase.ownerType != domain.ImageOwnerTitle || useCase.ownerID != "title-id" {
		t.Fatalf("owner = %q/%q", useCase.ownerType, useCase.ownerID)
	}
	var body ListCatalogImagesResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Images) != 1 || body.Images[0].URL != "https://images.example/poster.jpg" ||
		body.Images[0].License != "CC BY 4.0" || body.Images[0].Attribution != "Example creator" || !body.Images[0].IsPrimary {
		t.Fatalf("unexpected image response: %+v", body)
	}
}

func TestAdminCreateImageRouteBindsOwnerAndLicenseMetadata(t *testing.T) {
	gin.SetMode(gin.TestMode)
	useCase := &createCatalogImageUseCaseStub{}
	handler := NewAdminImageHandler(useCase, updateCatalogImageUseCaseStub{}, deleteCatalogImageUseCaseStub{})
	router := gin.New()
	RegisterAdminImageRoutes(router.Group("/admin/catalog"), handler)
	request := httptest.NewRequest(http.MethodPost, "/admin/catalog/people/person-id/images", strings.NewReader(
		`{"image_type":"profile","url":"https://images.example/profile.jpg","attribution":"Creator","source_url":"https://images.example/source","license":"CC BY 4.0"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if useCase.ownerType != domain.ImageOwnerPerson || useCase.ownerID != "person-id" ||
		useCase.input.ImageType != "profile" || useCase.input.License != "CC BY 4.0" {
		t.Fatalf("create input = owner %q/%q, %+v", useCase.ownerType, useCase.ownerID, useCase.input)
	}
}
