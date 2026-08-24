package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"

	"github.com/gin-gonic/gin"
)

type contextKey string

const (
	HeaderRequestID = "X-Request-ID"

	requestIDContextKey contextKey = "request_id"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader(HeaderRequestID)

		if requestID == "" {
			requestID = newRequestID()
		}

		ctx := context.WithValue(
			c.Request.Context(),
			requestIDContextKey,
			requestID,
		)

		c.Request = c.Request.WithContext(ctx)

		c.Set("request_id", requestID)
		c.Header(HeaderRequestID, requestID)

		c.Next()
	}
}

func RequestIDFromContext(ctx context.Context) string {
	requestID, ok := ctx.Value(requestIDContextKey).(string)
	if !ok {
		return ""
	}

	return requestID
}

func newRequestID() string {
	value := make([]byte, 16)

	if _, err := rand.Read(value); err != nil {
		slog.Error(
			"failed to generate request id",
			"error", err,
		)

		return "unknown"
	}

	return hex.EncodeToString(value)
}
