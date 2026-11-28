package healthhttp

import "github.com/gin-gonic/gin"

func RegisterRoutes(group *gin.RouterGroup) {
	group.GET("/live", live)
}
