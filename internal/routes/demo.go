package routes

import (
	"gobase/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterDemoRoutes(r *gin.RouterGroup) {
	demoHandler := handler.NewDemoHandler()

	demoGroup := r.Group("/demo")
	demoGroup.GET("/list", demoHandler.List)
}
