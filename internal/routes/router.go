package routes

import (
	"gobase/internal/config"
	"gobase/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	gin.SetMode(cfg.App.GinMode)

	r := gin.New()

	r.Use(gin.Recovery())

	base := r.Group(cfg.App.ApiPrefix)
	base.GET("/health", handler.NewHealthHandler().HealthCheck)

	RegisterRoutes(base)

	return r
}

func RegisterRoutes(base *gin.RouterGroup) {
	RegisterDemoRoutes(base)
	//...
}
