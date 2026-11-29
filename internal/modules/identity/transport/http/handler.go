package identityhttp

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/goodaarzii/Cinama/internal/modules/identity/application"
	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type RegisterUseCase interface {
	Execute(
		ctx context.Context,
		input application.RegisterInput,
	) (domain.User, error)
}

type Handler struct {
	register RegisterUseCase
}

func NewHandler(
	register RegisterUseCase,
) *Handler {
	return &Handler{
		register: register,
	}
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	user, err := h.register.Execute(
		c.Request.Context(),
		application.RegisterInput{
			Email:    req.Email,
			Password: req.Password,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEmailAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{
				"error": "email already registered",
			})

		case errors.Is(err, domain.ErrInvalidEmail):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid email address",
			})

		case errors.Is(err, domain.ErrInvalidPassword):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "password must be between 12 and 128 characters",
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}

		return
	}

	response := UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	c.JSON(http.StatusCreated, response)
}
