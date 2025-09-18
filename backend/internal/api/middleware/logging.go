package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func LoggingMiddleware(logger *logrus.Logger) gin.HandlerFunc {
	return gin.LoggerWithConfig(gin.LoggerConfig{
		Formatter: func(param gin.LogFormatterParams) string {
			logger.WithFields(logrus.Fields{
				"status_code": param.StatusCode,
				"latency":     param.Latency,
				"client_ip":   param.ClientIP,
				"method":      param.Method,
				"path":        param.Path,
				"error":       param.ErrorMessage,
				"user_agent":  param.Request.UserAgent(),
				"timestamp":   param.TimeStamp.Format(time.RFC3339),
			}).Info("HTTP Request")

			return ""
		},
		Output:    logger.Out,
		SkipPaths: []string{"/health"},
	})
}
