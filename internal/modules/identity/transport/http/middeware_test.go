package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/identity/domain"
)

type middlewareTestRoleReader struct {
	role domain.Role
	err  error
}

func (r middlewareTestRoleReader) GetRoleByID(context.Context, string) (domain.Role, error) {
	return r.role, r.err
}

func TestAdminMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name   string
		userID string
		role   domain.Role
		err    error
		want   int
	}{
		{name: "admin is allowed", userID: "user-1", role: domain.RoleAdmin, want: http.StatusNoContent},
		{name: "regular user is forbidden", userID: "user-1", role: domain.RoleUser, want: http.StatusForbidden},
		{name: "deleted user is unauthorized", userID: "user-1", err: domain.ErrUserNotFound, want: http.StatusUnauthorized},
		{name: "role lookup failure is internal error", userID: "user-1", err: errors.New("database unavailable"), want: http.StatusInternalServerError},
		{name: "missing authenticated user is unauthorized", want: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(func(c *gin.Context) {
				if tt.userID != "" {
					c.Set(AuthenticatedUserIDKey, tt.userID)
				}
				c.Next()
			})
			router.Use(AdminMiddleware(middlewareTestRoleReader{role: tt.role, err: tt.err}))
			router.GET("/admin", func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})

			request := httptest.NewRequest(http.MethodGet, "/admin", nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d", response.Code, tt.want)
			}
		})
	}
}
