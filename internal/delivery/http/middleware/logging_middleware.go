package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func LoggingMiddleware(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		fields := logrus.Fields{
			"status":     c.Writer.Status(),
			"method":     c.Request.Method,
			"path":       path,
			"query":      query,
			"ip":         c.ClientIP(),
			"user-agent": c.Request.UserAgent(),
			"latency":    latency,
			"request_id": c.GetString("request_id"),
		}

		if gin.Mode() == gin.DebugMode {
			fields["headers"] = c.Request.Header
		}

		entry := logger.WithFields(fields)

		if len(c.Errors) > 0 {
			entry.Error(c.Errors.String())
		} else {
			msg := "Request processed"
			switch {
			case c.Writer.Status() >= 500:
				entry.Error(msg)
			case c.Writer.Status() >= 400:
				entry.Warn(msg)
			default:
				entry.Info(msg)
			}
		}
	}
}
