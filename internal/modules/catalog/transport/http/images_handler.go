package http

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
	"github.com/goodaarzii/Cinama/internal/transport/httpresponse"
)

type ListCatalogImagesUseCase interface {
	Execute(context.Context, domain.ImageOwnerType, string) ([]domain.CatalogImage, error)
}

type CreateCatalogImageUseCase interface {
	Execute(context.Context, domain.ImageOwnerType, string, application.CreateCatalogImageInput) (domain.CatalogImage, error)
}

type UpdateCatalogImageUseCase interface {
	Execute(context.Context, string, application.UpdateCatalogImageInput) (domain.CatalogImage, error)
}

type DeleteCatalogImageUseCase interface {
	Execute(context.Context, string) error
}

type ImageHandler struct {
	listImages ListCatalogImagesUseCase
}

func NewImageHandler(listImages ListCatalogImagesUseCase) *ImageHandler {
	return &ImageHandler{listImages: listImages}
}

type AdminImageHandler struct {
	createImage CreateCatalogImageUseCase
	updateImage UpdateCatalogImageUseCase
	deleteImage DeleteCatalogImageUseCase
}

func NewAdminImageHandler(
	createImage CreateCatalogImageUseCase,
	updateImage UpdateCatalogImageUseCase,
	deleteImage DeleteCatalogImageUseCase,
) *AdminImageHandler {
	return &AdminImageHandler{createImage: createImage, updateImage: updateImage, deleteImage: deleteImage}
}

type CatalogImageResponse struct {
	ID          string    `json:"id"`
	OwnerType   string    `json:"owner_type"`
	OwnerID     string    `json:"owner_id"`
	ImageType   string    `json:"image_type"`
	URL         string    `json:"url"`
	AltText     string    `json:"alt_text"`
	Attribution string    `json:"attribution"`
	SourceURL   string    `json:"source_url"`
	License     string    `json:"license"`
	SortOrder   int32     `json:"sort_order"`
	IsPrimary   bool      `json:"is_primary"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListCatalogImagesResponse struct {
	Images []CatalogImageResponse `json:"images"`
}

type CreateCatalogImageRequest struct {
	ImageType   string `json:"image_type"`
	URL         string `json:"url"`
	AltText     string `json:"alt_text"`
	Attribution string `json:"attribution"`
	SourceURL   string `json:"source_url"`
	License     string `json:"license"`
	SortOrder   int32  `json:"sort_order"`
	IsPrimary   bool   `json:"is_primary"`
}

type UpdateCatalogImageRequest struct {
	URL         patchField[string] `json:"url"`
	AltText     patchField[string] `json:"alt_text"`
	Attribution patchField[string] `json:"attribution"`
	SourceURL   patchField[string] `json:"source_url"`
	License     patchField[string] `json:"license"`
	SortOrder   patchField[int32]  `json:"sort_order"`
	IsPrimary   patchField[bool]   `json:"is_primary"`
}

func (h *ImageHandler) ListImages(c *gin.Context) {
	ownerType, valid := imageOwnerTypeFromRoute(c.Param("ownerType"))
	if !valid {
		writeCatalogError(c, domain.ErrImageOwnerNotFound)
		return
	}
	images, err := h.listImages.Execute(c.Request.Context(), ownerType, c.Param("ownerID"))
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	response := ListCatalogImagesResponse{Images: make([]CatalogImageResponse, 0, len(images))}
	for _, image := range images {
		response.Images = append(response.Images, toCatalogImageResponse(image))
	}
	c.JSON(http.StatusOK, response)
}

func (h *AdminImageHandler) CreateImage(c *gin.Context) {
	ownerType, valid := imageOwnerTypeFromRoute(c.Param("ownerType"))
	if !valid {
		writeCatalogError(c, domain.ErrImageOwnerNotFound)
		return
	}
	var request CreateCatalogImageRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	image, err := h.createImage.Execute(c.Request.Context(), ownerType, c.Param("ownerID"), application.CreateCatalogImageInput{
		ImageType:   request.ImageType,
		URL:         request.URL,
		AltText:     request.AltText,
		Attribution: request.Attribution,
		SourceURL:   request.SourceURL,
		License:     request.License,
		SortOrder:   request.SortOrder,
		IsPrimary:   request.IsPrimary,
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toCatalogImageResponse(image))
}

func (h *AdminImageHandler) UpdateImage(c *gin.Context) {
	var request UpdateCatalogImageRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	image, err := h.updateImage.Execute(c.Request.Context(), c.Param("imageID"), application.UpdateCatalogImageInput{
		URL:         request.URL.applicationField(),
		AltText:     request.AltText.applicationField(),
		Attribution: request.Attribution.applicationField(),
		SourceURL:   request.SourceURL.applicationField(),
		License:     request.License.applicationField(),
		SortOrder:   request.SortOrder.applicationField(),
		IsPrimary:   request.IsPrimary.applicationField(),
	})
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, toCatalogImageResponse(image))
}

func (h *AdminImageHandler) DeleteImage(c *gin.Context) {
	if err := h.deleteImage.Execute(c.Request.Context(), c.Param("imageID")); err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpresponse.SuccessResponse{
		Success: true,
		Message: "Image deleted successfully.",
	})
}

func imageOwnerTypeFromRoute(value string) (domain.ImageOwnerType, bool) {
	switch value {
	case "titles":
		return domain.ImageOwnerTitle, true
	case "people":
		return domain.ImageOwnerPerson, true
	case "seasons":
		return domain.ImageOwnerSeason, true
	case "episodes":
		return domain.ImageOwnerEpisode, true
	default:
		return "", false
	}
}

func toCatalogImageResponse(image domain.CatalogImage) CatalogImageResponse {
	return CatalogImageResponse{
		ID:          image.ID,
		OwnerType:   string(image.OwnerType),
		OwnerID:     image.OwnerID,
		ImageType:   image.ImageType,
		URL:         image.URL,
		AltText:     image.AltText,
		Attribution: image.Attribution,
		SourceURL:   image.SourceURL,
		License:     image.License,
		SortOrder:   image.SortOrder,
		IsPrimary:   image.IsPrimary,
		CreatedAt:   image.CreatedAt,
		UpdatedAt:   image.UpdatedAt,
	}
}
