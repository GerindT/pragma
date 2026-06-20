package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type ipLimiter struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
}

var ipLimiters = &ipLimiter{
	limiters: make(map[string]*rate.Limiter),
}

// getLimiter returns the rate.Limiter for a given scope key, creating one if needed.
// Each unique scope (e.g. "ai-customer:60:60") gets its own bucket so login limits
// do not bleed into AI limits for the same IP.
func (l *ipLimiter) getLimiter(scopeKey string, limit int, window time.Duration) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()

	lim, ok := l.limiters[scopeKey]
	if !ok {
		r := rate.Limit(float64(limit) / window.Seconds())
		lim = rate.NewLimiter(r, limit)
		l.limiters[scopeKey] = lim
	}
	return lim
}

func scopeKey(ip, name string, limit int, window time.Duration) string {
	return fmt.Sprintf("%s:%s:%d:%d", ip, name, limit, int(window.Seconds()))
}

// RateLimit returns a Gin middleware that rate-limits requests per IP.
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	return RateLimitNamed("default", limit, window)
}

// RateLimitNamed scopes the bucket separately from other named limiters.
func RateLimitNamed(name string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := scopeKey(ip, name, limit, window)
		lim := ipLimiters.getLimiter(key, limit, window)

		if !lim.Allow() {
			reservation := lim.Reserve()
			retryAfter := int(reservation.Delay().Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			reservation.Cancel()

			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":               "Too many requests",
				"retry_after_seconds": retryAfter,
			})
			return
		}

		c.Next()
	}
}

// OptionalRateLimit skips limiting when disabled via env or limit <= 0.
func OptionalRateLimit(name string, defaultLimit int, window time.Duration, envKey string) gin.HandlerFunc {
	limit := defaultLimit
	if v := os.Getenv(envKey); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	if limit <= 0 || strings.EqualFold(os.Getenv("AI_RATE_LIMIT_DISABLED"), "true") {
		return func(c *gin.Context) { c.Next() }
	}
	return RateLimitNamed(name, limit, window)
}

// LoginRateLimit limits login attempts to 5 per minute per IP.
func LoginRateLimit() gin.HandlerFunc {
	return RateLimitNamed("auth-login", 5, 1*time.Minute)
}

// PostRateLimit limits POST/PUT/PATCH/DELETE to 30 per minute per IP.
func PostRateLimit() gin.HandlerFunc {
	return RateLimitNamed("post", 30, 1*time.Minute)
}

// GetRateLimit limits GET requests to 60 per minute per IP.
func GetRateLimit() gin.HandlerFunc {
	return RateLimitNamed("get", 60, 1*time.Minute)
}

// WSRateLimit limits WebSocket connections — applied as a simple concurrency gate.
func WSRateLimit(limit int) (rateLimit gin.HandlerFunc, release func(ip string)) {
	mu := &sync.Mutex{}
	connections := make(map[string]int)

	rateLimit = func(c *gin.Context) {
		ip := c.ClientIP()
		mu.Lock()
		count := connections[ip]
		if count >= limit {
			mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":               "Too many WebSocket connections",
				"retry_after_seconds": 30,
			})
			return
		}
		connections[ip] = count + 1
		mu.Unlock()
		c.Next()
	}

	release = func(ip string) {
		mu.Lock()
		if connections[ip] > 0 {
			connections[ip]--
		}
		mu.Unlock()
	}

	return rateLimit, release
}
