package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const AuthenticatedUserIDKey = "authenticated_user_id"

type TokenVerifier interface {
	Verify(token string) (string, error)
}

func AuthMiddleware(tokenVerifier TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header is required",
			})
			return
		}

		parts := strings.Fields(authHeader)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header format",
			})
			return
		}

		userID, err := tokenVerifier.Verify(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token",
			})
			return
		}

		c.Set(AuthenticatedUserIDKey, userID)

		c.Next()
	}
}

func GetAuthenticatedUserID(c *gin.Context) (string, bool) {
	value, exists := c.Get(AuthenticatedUserIDKey)
	if !exists {
		return "", false
	}

	userID, ok := value.(string)
	if !ok || userID == "" {
		return "", false
	}

	return userID, true
}
