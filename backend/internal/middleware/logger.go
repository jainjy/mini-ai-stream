package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/andrianina/mini-ai-stream/internal/utils"
)

// Logger is a middleware that logs each HTTP request.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// Process request
		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		fields := []zap.Field{
			zap.Int("status", statusCode),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.Duration("latency", latency),
			zap.String("ip", c.ClientIP()),
			zap.String("user-agent", c.Request.UserAgent()),
		}

		if len(c.Errors) > 0 {
			for _, e := range c.Errors {
				fields = append(fields, zap.String("error", e.Err.Error()))
			}
			utils.GetLogger().Error("Request completed with errors", fields...)
		} else if statusCode >= 500 {
			utils.GetLogger().Error("Server error", fields...)
		} else if statusCode >= 400 {
			utils.GetLogger().Warn("Client error", fields...)
		} else {
			utils.GetLogger().Info("Request completed", fields...)
		}
	}
}
