package healthhttp

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
