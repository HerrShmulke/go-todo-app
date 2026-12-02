package ratelimit

import (
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func (l *Limiter) Middleware(
	scope string,
	limit int,
	window time.Duration,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, retryAfter, err := l.Allow(
			c.Request.Context(),
			scope,
			c.ClientIP(),
			limit,
			window,
		)

		if err != nil {
			slog.Error(
				"rate limit check failed",
				"scope", scope,
				"error", err,
			)

			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "service temporarily unavailable",
			})
			return
		}

		if !allowed {
			WriteRateLimitResponse(c, retryAfter)
			return
		}

		c.Next()
	}
}

func WriteRateLimitResponse(
	c *gin.Context,
	retryAfter time.Duration,
) {
	seconds := int(math.Ceil(retryAfter.Seconds()))
	if seconds < 1 {
		seconds = 1
	}

	c.Header("Retry-After", strconv.Itoa(seconds))

	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"error":      "too many requests",
		"retryAfter": seconds,
	})
}
