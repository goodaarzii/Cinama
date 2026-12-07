package http

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	"github.com/goodaarzii/Cinama/internal/modules/reviews/domain"
	"github.com/goodaarzii/Cinama/internal/transport/httpresponse"
)

type ListReviewsUseCase interface {
	Execute(context.Context, string, int32, int32, domain.ReviewSort) (domain.ReviewList, error)
}

type CreateReviewUseCase interface {
	Execute(context.Context, string, string, string, int32, string) (domain.Review, error)
}

type GetOwnReviewUseCase interface {
	Execute(context.Context, string, string, string) (domain.Review, error)
}

type UpdateReviewUseCase interface {
	Execute(context.Context, string, string, string, int32, string) (domain.Review, error)
}

type DeleteReviewUseCase interface {
	Execute(context.Context, string, string, string) error
}

type Handler struct {
	list   ListReviewsUseCase
	getOwn GetOwnReviewUseCase
	create CreateReviewUseCase
	update UpdateReviewUseCase
	delete DeleteReviewUseCase
}

func NewHandler(
	list ListReviewsUseCase,
	getOwn GetOwnReviewUseCase,
	create CreateReviewUseCase,
	update UpdateReviewUseCase,
	delete DeleteReviewUseCase,
) *Handler {
	return &Handler{list: list, getOwn: getOwn, create: create, update: update, delete: delete}
}

type ReviewRequest struct {
	Rating int32  `json:"rating" binding:"required,min=1,max=5"`
	Body   string `json:"body"`
}

type ReviewResponse struct {
	ID          string    `json:"id"`
	TitleID     string    `json:"title_id"`
	ProfileID   string    `json:"profile_id"`
	ProfileName string    `json:"profile_name"`
	Rating      int32     `json:"rating"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PaginationResponse struct {
	Page       int32 `json:"page"`
	PageSize   int32 `json:"page_size"`
	TotalCount int64 `json:"total_count"`
	TotalPages int64 `json:"total_pages"`
}

type ListReviewsResponse struct {
	AverageRating float64            `json:"average_rating"`
	ReviewCount   int64              `json:"review_count"`
	Reviews       []ReviewResponse   `json:"reviews"`
	Pagination    PaginationResponse `json:"pagination"`
}

func (h *Handler) ListReviews(c *gin.Context) {
	page, err := parsePageParameter(c.Query("page"), 1)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid page")
		return
	}
	pageSize, err := parsePageParameter(c.Query("page_size"), 10)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid page_size")
		return
	}
	result, err := h.list.Execute(c.Request.Context(), c.Param("titleID"), page, pageSize, domain.ReviewSort(c.Query("sort")))
	if err != nil {
		writeDomainError(c, err)
		return
	}
	response := ListReviewsResponse{
		AverageRating: result.AverageRating,
		ReviewCount:   result.ReviewCount,
		Reviews:       make([]ReviewResponse, 0, len(result.Reviews)),
		Pagination: PaginationResponse{
			Page:       result.Pagination.Page,
			PageSize:   result.Pagination.PageSize,
			TotalCount: result.Pagination.TotalCount,
			TotalPages: result.Pagination.TotalPages,
		},
	}
	for _, review := range result.Reviews {
		response.Reviews = append(response.Reviews, toReviewResponse(review))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) CreateReview(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		writeError(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	var request ReviewRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}
	review, err := h.create.Execute(c.Request.Context(), userID, c.Param("profileID"), c.Param("titleID"), request.Rating, request.Body)
	if err != nil {
		writeDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toReviewResponse(review))
}

func (h *Handler) GetOwnReview(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		writeError(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	review, err := h.getOwn.Execute(c.Request.Context(), userID, c.Param("profileID"), c.Param("titleID"))
	if err != nil {
		writeDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, toReviewResponse(review))
}

func (h *Handler) UpdateReview(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		writeError(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	var request ReviewRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}
	review, err := h.update.Execute(c.Request.Context(), userID, c.Param("profileID"), c.Param("titleID"), request.Rating, request.Body)
	if err != nil {
		writeDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, toReviewResponse(review))
}

func (h *Handler) DeleteReview(c *gin.Context) {
	userID, exists := identityhttp.GetAuthenticatedUserID(c)
	if !exists {
		writeError(c, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := h.delete.Execute(c.Request.Context(), userID, c.Param("profileID"), c.Param("titleID")); err != nil {
		writeDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpresponse.SuccessResponse{Success: true, Message: "Review deleted successfully."})
}

func parsePageParameter(value string, fallback int32) (int32, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil || parsed < 1 {
		return 0, domain.ErrInvalidInput
	}
	return int32(parsed), nil
}

func toReviewResponse(review domain.Review) ReviewResponse {
	return ReviewResponse{
		ID:          review.ID,
		TitleID:     review.TitleID,
		ProfileID:   review.ProfileID,
		ProfileName: review.ProfileName,
		Rating:      review.Rating,
		Body:        review.Body,
		CreatedAt:   review.CreatedAt,
		UpdatedAt:   review.UpdatedAt,
	}
}

func writeDomainError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(c, http.StatusBadRequest, "invalid review input")
	case errors.Is(err, domain.ErrProfileNotFound):
		writeError(c, http.StatusNotFound, "profile not found")
	case errors.Is(err, domain.ErrTitleNotFound):
		writeError(c, http.StatusNotFound, "active catalog title not found")
	case errors.Is(err, domain.ErrReviewNotFound):
		writeError(c, http.StatusNotFound, "review not found")
	case errors.Is(err, domain.ErrReviewAlreadyExists):
		writeError(c, http.StatusConflict, "this profile already reviewed the title")
	default:
		writeError(c, http.StatusInternalServerError, "internal server error")
	}
}

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
