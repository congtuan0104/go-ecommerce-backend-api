package app

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func readinessHandler(postgresPing, redisPing func(context.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		dependencies := gin.H{"postgres": "ok", "redis": "ok"}
		status := http.StatusOK
		if err := postgresPing(ctx); err != nil {
			dependencies["postgres"] = "unavailable"
			status = http.StatusServiceUnavailable
		}
		if err := redisPing(ctx); err != nil {
			dependencies["redis"] = "unavailable"
			status = http.StatusServiceUnavailable
		}

		state := "ready"
		if status != http.StatusOK {
			state = "not_ready"
		}
		c.JSON(status, gin.H{"status": state, "dependencies": dependencies})
	}
}
