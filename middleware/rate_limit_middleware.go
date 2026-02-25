package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sociomile/pkg/redis"
	"time"

	"github.com/gin-gonic/gin"
)

func RateLimitMiddleware(limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.Background()
		client := redis.GetClient()

		if client == nil {
			slog.Warn("Redis not available, skipping rate limit")
			c.Next()
			return
		}

		tenantID := c.GetHeader("X-Tenant-ID")
		if tenantID == "" {
			tenantID = c.ClientIP()
		}

		key := fmt.Sprintf("rate_limit:%s", tenantID)

		count, err := client.Incr(ctx, key).Result()
		if err != nil {
			slog.Error("Redis rate limit error",
				"key", key,
				"error", err,
			)
			c.Next()
			return
		}

		if count == 1 {
			client.Expire(ctx, key, window)
		}

		if count > int64(limit) {
			slog.Warn("Rate limit exceeded",
				"key", key,
				"count", count,
				"limit", limit,
			)

			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", time.Now().Add(window).Format(time.RFC3339))

			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Too many requests. Please try again later.",
				"data":    nil,
			})
			c.Abort()
			return
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", limit-int(count)))
		c.Header("X-RateLimit-Reset", time.Now().Add(window).Format(time.RFC3339))

		c.Next()
	}
}
