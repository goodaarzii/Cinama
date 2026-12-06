package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	"github.com/goodaarzii/Cinama/internal/modules/profiles/domain"
	"github.com/goodaarzii/Cinama/internal/transport/httpresponse"
)

type CreateProfileUseCase interface {
	Execute(ctx context.Context, userID, name string) (domain.Profile, error)
}

type ListProfilesUseCase interface {
	Execute(ctx context.Context, userID string) ([]domain.Profile, error)
}

type GetProfileUseCase interface {
	Execute(ctx context.Context, userID, profileID string) (domain.Profile, error)
}

type UpdateProfileUseCase interface {
	Execute(ctx context.Context, userID, profileID, name string) (domain.Profile, error)
}

type DeleteProfileUseCase interface {
	Execute(ctx context.Context, userID, profileID string) error
}

type Handler struct {
	createProfile CreateProfileUseCase
	listProfiles  ListProfilesUseCase
	getProfile    GetProfileUseCase
	updateProfile UpdateProfileUseCase
	deleteProfile DeleteProfileUseCase
}

func NewHandler(
	createProfile CreateProfileUseCase,
	listProfiles ListProfilesUseCase,
	getProfile GetProfileUseCase,
	updateProfile UpdateProfileUseCase,
	deleteProfile DeleteProfileUseCase,
) *Handler {
	return &Handler{
		createProfile: createProfile,
		listProfiles:  listProfiles,
		getProfile:    getProfile,
		updateProfile: updateProfile,
		deleteProfile: deleteProfile,
	}
}

type CreateProfileRequest struct {
	Name string `json:"name" binding:"required"`
}

type UpdateProfileRequest struct {
	Name string `json:"name" binding:"required"`
}

type ProfileResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListProfilesResponse struct {
	Profiles []ProfileResponse `json:"profiles"`
}

func toProfileResponse(profile domain.Profile) ProfileResponse {
	return ProfileResponse{
		ID:        profile.ID,
		Name:      profile.Name,
		CreatedAt: profile.CreatedAt,
		UpdatedAt: profile.UpdatedAt,
	}
}

func (h *Handler) List(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	profiles, err := h.listProfiles.Execute(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	response := ListProfilesResponse{Profiles: make([]ProfileResponse, 0, len(profiles))}
	for _, profile := range profiles {
		response.Profiles = append(response.Profiles, toProfileResponse(profile))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) Create(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	profile, err := h.createProfile.Execute(c.Request.Context(), userID, req.Name)
	if err != nil {
		writeProfileError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toProfileResponse(profile))
}

func (h *Handler) Get(c *gin.Context) {
	profile, ok := h.getOwnedProfile(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, toProfileResponse(profile))
}

func (h *Handler) Select(c *gin.Context) {
	profile, ok := h.getOwnedProfile(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, toProfileResponse(profile))
}

func (h *Handler) Update(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	profile, err := h.updateProfile.Execute(
		c.Request.Context(),
		userID,
		c.Param("profileID"),
		req.Name,
	)
	if err != nil {
		writeProfileError(c, err)
		return
	}

	c.JSON(http.StatusOK, toProfileResponse(profile))
}

func (h *Handler) Delete(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.deleteProfile.Execute(c.Request.Context(), userID, c.Param("profileID")); err != nil {
		writeProfileError(c, err)
		return
	}

	c.JSON(http.StatusOK, httpresponse.SuccessResponse{
		Success: true,
		Message: "Profile deleted successfully.",
	})
}

func (h *Handler) getOwnedProfile(c *gin.Context) (domain.Profile, bool) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return domain.Profile{}, false
	}

	profile, err := h.getProfile.Execute(c.Request.Context(), userID, c.Param("profileID"))
	if err != nil {
		writeProfileError(c, err)
		return domain.Profile{}, false
	}

	return profile, true
}

func writeProfileError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidProfileName):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrProfileNameTaken):
		c.JSON(http.StatusConflict, gin.H{"error": "profile name already exists"})
	case errors.Is(err, domain.ErrProfileNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "profile not found"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
