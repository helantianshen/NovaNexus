package middleware

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"golang.org/x/time/rate"
)

// RateLimit 令牌桶限流中间件，qps 为每秒允许的请求数。
func RateLimit(qps int) app.HandlerFunc {
	if qps <= 0 {
		qps = 1000
	}
	limiter := rate.NewLimiter(rate.Limit(qps), qps)
	return func(ctx context.Context, c *app.RequestContext) {
		if !limiter.Allow() {
			c.AbortWithStatusJSON(429, map[string]interface{}{
				"code": 10429,
				"msg":  "too many requests",
			})
			return
		}
		c.Next(ctx)
	}
}

// RateLimitWithBurst 令牌桶限流中间件，支持配置突发容量。
func RateLimitWithBurst(qps, burst int) app.HandlerFunc {
	if qps <= 0 {
		qps = 1000
	}
	if burst <= 0 {
		burst = qps
	}
	limiter := rate.NewLimiter(rate.Limit(qps), burst)

	// 定时预热令牌桶，避免首次请求因桶空而被限流。
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			_ = limiter.Allow()
		}
	}()

	return func(ctx context.Context, c *app.RequestContext) {
		if !limiter.Allow() {
			c.AbortWithStatusJSON(429, map[string]interface{}{
				"code": 10429,
				"msg":  "too many requests",
			})
			return
		}
		c.Next(ctx)
	}
}
