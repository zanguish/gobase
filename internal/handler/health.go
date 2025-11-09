package handler

import (
	"gobase/pkg/resp"
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	healthInfo := map[string]interface{}{
		"status":     "healthy",
		"message":    "Service is running normally",
		"goVersion":  runtime.Version(),
		"goOs":       runtime.GOOS,
		"goArch":     runtime.GOARCH,
		"goroutines": runtime.NumGoroutine(),
		"memory": map[string]uint64{
			"alloc":      memStats.Alloc,
			"totalAlloc": memStats.TotalAlloc,
			"sys":        memStats.Sys,
		},
		"headers": c.Request.Header,
	}

	c.JSON(http.StatusOK, resp.OK.WithData(healthInfo))
}
