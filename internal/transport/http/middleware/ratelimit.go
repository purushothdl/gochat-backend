package middleware

import (
	"context"
	"net/http"
	"strconv"
	"time"

	redisClient "github.com/redis/go-redis/v9"
	"github.com/purushothdl/gochat-backend/internal/config"
)

// RateLimiter represents a rate limiter using Redis
type RateLimiter struct {
	redisClient *redisClient.Client
	config      *config.Config
}

// NewRateLimiter creates a new rate limiter instance
func NewRateLimiter(redisClient *redisClient.Client, cfg *config.Config) *RateLimiter {
	return &RateLimiter{
		redisClient: redisClient,
		config:      cfg,
	}
}

// RateLimitMiddleware creates middleware for rate limiting
func (rl *RateLimiter) RateLimitMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip rate limiting for health checks in development
			if rl.config.Server.Env == "development" && r.URL.Path == "/health" {
				next.ServeHTTP(w, r)
				return
			}

			// Get client identifier (IP + optional user agent)
			clientID := rl.getClientIdentifier(r)
			
			// Different limits for different endpoint types
			limit := rl.getRateLimit(r)
			
			// Check rate limit
			allowed, remaining, resetTime := rl.checkRateLimit(r.Context(), clientID, limit)
			
			if !allowed {
				// Set rate limit headers
				w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit.Requests))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetTime, 10))
				w.Header().Set("Retry-After", strconv.FormatInt(resetTime-time.Now().Unix(), 10))
				
				// Return 429 Too Many Requests
				http.Error(w, "Rate limit exceeded. Please try again later.", http.StatusTooManyRequests)
				return
			}
			
			// Set rate limit headers for allowed requests
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit.Requests))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetTime, 10))
			
			next.ServeHTTP(w, r)
		})
	}
}

// getClientIdentifier generates a unique identifier for the client
func (rl *RateLimiter) getClientIdentifier(r *http.Request) string {
	// Get IP address - use RemoteAddr as fallback if GetRealIP is not available
	ip := r.RemoteAddr
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		ip = forwarded
	} else if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		ip = realIP
	}
	
	// Add user agent for better identification
	userAgent := r.UserAgent()
	
	// For authenticated users, include user ID
	if userID := r.Context().Value("user_id"); userID != nil {
		return ip + ":" + userAgent + ":" + userID.(string)
	}
	
	return ip + ":" + userAgent
}

// RateLimitConfig defines rate limit configuration
type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

// getRateLimit returns appropriate rate limit based on endpoint
func (rl *RateLimiter) getRateLimit(r *http.Request) RateLimitConfig {
	path := r.URL.Path
	method := r.Method
	
	// Strict limits for authentication endpoints
	if path == "/api/v1/auth/login" || path == "/api/v1/auth/register" {
		return RateLimitConfig{
			Requests: 5,  // 5 requests
			Window:   time.Minute,
		}
	}
	
	// Moderate limits for password reset
	if path == "/api/v1/auth/forgot-password" || path == "/api/v1/auth/reset-password" {
		return RateLimitConfig{
			Requests: 3,  // 3 requests
			Window:   time.Minute,
		}
	}
	
	// General API limits
	if len(path) >= 7 && path[:7] == "/api/v1/" {
		switch method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			return RateLimitConfig{
				Requests: 100,  // 100 requests
				Window:   time.Minute,
			}
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			return RateLimitConfig{
				Requests: 50,   // 50 requests
				Window:   time.Minute,
			}
		}
	}
	
	// Default limits for non-API endpoints
	return RateLimitConfig{
		Requests: 200,  // 200 requests
		Window:   time.Minute,
	}
}

// checkRateLimit checks if the client is within rate limits
func (rl *RateLimiter) checkRateLimit(ctx context.Context, clientID string, limit RateLimitConfig) (bool, int, int64) {
	key := "rate_limit:" + clientID
	
	now := time.Now().Unix()
	windowStart := now - int64(limit.Window.Seconds())
	
	// Use Redis pipeline for atomic operations
	pipe := rl.redisClient.Pipeline()
	
	// Remove old entries
	zrem := pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart, 10))
	
	// Add current request
	zadd := pipe.ZAdd(ctx, key, redisClient.Z{Score: float64(now), Member: now})
	
	// Count requests in current window
	zcount := pipe.ZCount(ctx, key, strconv.FormatInt(windowStart, 10), "+inf")
	
	// Set expiration
	expire := pipe.Expire(ctx, key, limit.Window)
	
	// Execute pipeline
	_, err := pipe.Exec(ctx)
	if err != nil {
		// If Redis fails, allow the request (fail open)
		return true, limit.Requests, now + int64(limit.Window.Seconds())
	}
	
	// Check results
	if zrem.Err() != nil || zadd.Err() != nil || zcount.Err() != nil || expire.Err() != nil {
		// If any operation fails, allow the request (fail open)
		return true, limit.Requests, now + int64(limit.Window.Seconds())
	}
	
	currentCount := int(zcount.Val())
	remaining := max(0, limit.Requests-currentCount)
	resetTime := now + int64(limit.Window.Seconds())
	
	// Allow if under limit
	if currentCount <= limit.Requests {
		return true, remaining, resetTime
	}
	
	// Rate limit exceeded
	return false, 0, resetTime
}

// Global rate limiter instance
var globalRateLimiter *RateLimiter

// InitializeRateLimiter initializes the global rate limiter
func InitializeRateLimiter(redisClient *redisClient.Client, cfg *config.Config) {
	globalRateLimiter = NewRateLimiter(redisClient, cfg)
}

// RateLimit returns the rate limiting middleware
func RateLimit() func(http.Handler) http.Handler {
	if globalRateLimiter == nil {
		// If rate limiter is not initialized, return a no-op middleware
		return func(next http.Handler) http.Handler {
			return next
		}
	}
	return globalRateLimiter.RateLimitMiddleware()
}