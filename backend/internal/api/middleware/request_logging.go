package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// RequestResponseLogger logs incoming requests and outgoing responses
func RequestResponseLogger(logger *logrus.Logger) gin.HandlerFunc {
	return gin.LoggerWithConfig(gin.LoggerConfig{
		Formatter: func(param gin.LogFormatterParams) string {
			// Custom logging logic here
			fields := logrus.Fields{
				"timestamp":     param.TimeStamp.Format(time.RFC3339),
				"status_code":   param.StatusCode,
				"latency_ms":    float64(param.Latency.Nanoseconds()) / 1000000,
				"client_ip":     param.ClientIP,
				"method":        param.Method,
				"path":          param.Path,
				"user_agent":    param.Request.UserAgent(),
				"response_size": param.BodySize,
			}

			if param.ErrorMessage != "" {
				fields["error"] = param.ErrorMessage
			}

			// Log at different levels based on status code
			switch {
			case param.StatusCode >= 500:
				logger.WithFields(fields).Error("Server Error")
			case param.StatusCode >= 400:
				logger.WithFields(fields).Warn("Client Error")
			case param.StatusCode >= 300:
				logger.WithFields(fields).Info("Redirect")
			default:
				logger.WithFields(fields).Info("Success")
			}

			return ""
		},
		Output:    logger.Out,
		SkipPaths: []string{"/health"}, // Skip health check endpoint
	})
}

// RequestBodyLogger logs request bodies for debugging (use carefully in production)
func RequestBodyLogger(logger *logrus.Logger) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Only log for specific endpoints and methods
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			// Read the body
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err != nil {
				logger.WithError(err).Warn("Failed to read request body")
				c.Next()
				return
			}

			// Restore the body for further processing
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

			// Parse and log (sanitize sensitive data)
			var requestBody map[string]interface{}
			if err := json.Unmarshal(bodyBytes, &requestBody); err == nil {
				// Remove sensitive fields
				sanitizedBody := sanitizeRequestBody(requestBody)

				logger.WithFields(logrus.Fields{
					"method":       c.Request.Method,
					"path":         c.Request.URL.Path,
					"request_body": sanitizedBody,
					"client_ip":    c.ClientIP(),
				}).Debug("Request received")
			}
		}

		c.Next()
	})
}

// sanitizeRequestBody removes sensitive information from logs
func sanitizeRequestBody(body map[string]interface{}) map[string]interface{} {
	sensitiveFields := []string{"password", "token", "secret", "key"}

	sanitized := make(map[string]interface{})
	for k, v := range body {
		// Check if field is sensitive
		isSensitive := false
		for _, sensitive := range sensitiveFields {
			if k == sensitive {
				sanitized[k] = "[REDACTED]"
				isSensitive = true
				break
			}
		}

		if !isSensitive {
			sanitized[k] = v
		}
	}

	return sanitized
}
