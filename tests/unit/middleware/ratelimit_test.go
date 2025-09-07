package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	redisClient "github.com/redis/go-redis/v9"
	"github.com/purushothdl/gochat-backend/internal/config"
	"github.com/purushothdl/gochat-backend/internal/transport/http/middleware"
	"github.com/purushothdl/gochat-backend/tests/testutils"
	"github.com/stretchr/testify/assert"
)

type RateLimitTestSuite struct {
	redisClient *redisClient.Client
	cfg         *config.Config
	limiter     *middleware.RateLimiter
}

func setupRateLimitTest(t *testing.T) *RateLimitTestSuite {
	t.Helper()
	
	cfg := testutils.NewTestConfig()
	redisClient := testutils.NewTestRedisClient(t)
	
	limiter := middleware.NewRateLimiter(redisClient, cfg)
	
	return &RateLimitTestSuite{
		redisClient: redisClient,
		cfg:         cfg,
		limiter:     limiter,
	}
}

func TestRateLimiter_AuthEndpoints(t *testing.T) {
	suite := setupRateLimitTest(t)
	
	tests := []struct {
		name       string
		path       string
		maxRequests int
		window      time.Duration
	}{
		{"Login endpoint", "/api/v1/auth/login", 5, time.Minute},
		{"Register endpoint", "/api/v1/auth/register", 5, time.Minute},
		{"Forgot password", "/api/v1/auth/forgot-password", 3, time.Minute},
		{"Reset password", "/api/v1/auth/reset-password", 3, time.Minute},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rateLimitMiddleware := suite.limiter.RateLimitMiddleware()
			
			// Make requests up to the limit
			for i := 0; i < tt.maxRequests; i++ {
				req := testutils.MockHTTPRequest("POST", tt.path, nil)
				w := httptest.NewRecorder()
				
				rateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
				})).ServeHTTP(w, req)
				
				assert.Equal(t, http.StatusOK, w.Code, "Request %d should be allowed", i+1)
			}
			
			// Next request should be rate limited
			req := testutils.MockHTTPRequest("POST", tt.path, nil)
			w := httptest.NewRecorder()
			
			rateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})).ServeHTTP(w, req)
			
			assert.Equal(t, http.StatusTooManyRequests, w.Code)
			assert.Contains(t, w.Body.String(), "Rate limit exceeded")
		})
	}
}

func TestRateLimiter_GeneralAPIEndpoints(t *testing.T) {
	suite := setupRateLimitTest(t)
	
	tests := []struct {
		name       string
		method     string
		path       string
		maxRequests int
	}{
		{"GET request", "GET", "/api/v1/users/profile", 100},
		{"POST request", "POST", "/api/v1/rooms", 50},
		{"PUT request", "PUT", "/api/v1/users/profile", 50},
		{"DELETE request", "DELETE", "/api/v1/rooms/123", 50},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			middleware := suite.limiter.RateLimitMiddleware()
			
			// Test first few requests are allowed
			for i := 0; i < 5; i++ {
				req := testutils.MockHTTPRequest(tt.method, tt.path, nil)
				w := httptest.NewRecorder()
				
				middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
				})).ServeHTTP(w, req)
				
				assert.Equal(t, http.StatusOK, w.Code)
			}
		})
	}
}

func TestRateLimiter_ClientIdentification(t *testing.T) {
	suite := setupRateLimitTest(t)
	middleware := suite.limiter.RateLimitMiddleware()
	
	// Test different clients have separate rate limits
	clients := []map[string]string{
		{"X-Forwarded-For": "192.168.1.1", "User-Agent": "Chrome"},
		{"X-Forwarded-For": "192.168.1.2", "User-Agent": "Firefox"},
		{"X-Real-IP": "10.0.0.1", "User-Agent": "Safari"},
	}
	
	for i, clientHeaders := range clients {
		t.Run("Client_"+strconv.Itoa(i), func(t *testing.T) {
			// Each client should be able to make requests independently
			for j := 0; j < 3; j++ {
				req := testutils.MockHTTPRequest("POST", "/api/v1/auth/login", clientHeaders)
				w := httptest.NewRecorder()
				
				middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
				})).ServeHTTP(w, req)
				
				assert.Equal(t, http.StatusOK, w.Code, "Client %d request %d should be allowed", i, j+1)
			}
		})
	}
}

func TestRateLimiter_RedisFailure(t *testing.T) {
	suite := setupRateLimitTest(t)
	
	// Close Redis connection to simulate failure
	suite.redisClient.Close()
	
	middleware := suite.limiter.RateLimitMiddleware()
	req := testutils.MockHTTPRequest("POST", "/api/v1/auth/login", nil)
	w := httptest.NewRecorder()
	
	middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, req)
	
	// Should fail open - allow requests when Redis is down
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimiter_HealthCheckBypass(t *testing.T) {
	suite := setupRateLimitTest(t)
	middleware := suite.limiter.RateLimitMiddleware()
	
	req := testutils.MockHTTPRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	
	middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, req)
	
	// Health checks should bypass rate limiting in test environment
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimiter_WindowExpiry(t *testing.T) {
	suite := setupRateLimitTest(t)
	middleware := suite.limiter.RateLimitMiddleware()
	
	path := "/api/v1/auth/login"
	
	// Use up the rate limit
	for i := 0; i < 5; i++ {
		req := testutils.MockHTTPRequest("POST", path, nil)
		w := httptest.NewRecorder()
		
		middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})).ServeHTTP(w, req)
		
		if i < 4 {
			assert.Equal(t, http.StatusOK, w.Code)
		} else {
			assert.Equal(t, http.StatusTooManyRequests, w.Code)
		}
	}
	
	// Wait for window to expire (use shorter window for testing)
	time.Sleep(100 * time.Millisecond)
	
	// Request should be allowed after window expires
	req := testutils.MockHTTPRequest("POST", path, nil)
	w := httptest.NewRecorder()
	
	middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimiter_NonAPIEndpoints(t *testing.T) {
	suite := setupRateLimitTest(t)
	middleware := suite.limiter.RateLimitMiddleware()
	
	paths := []string{"/static/style.css", "/health", "/favicon.ico"}
	
	for _, path := range paths {
		t.Run("Path_"+path, func(t *testing.T) {
			for i := 0; i < 10; i++ {
				req := testutils.MockHTTPRequest("GET", path, nil)
				w := httptest.NewRecorder()
				
				middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
				})).ServeHTTP(w, req)
				
				assert.Equal(t, http.StatusOK, w.Code, "Non-API endpoint should not be rate limited")
			}
		})
	}
}

func TestRateLimiter_Disabled(t *testing.T) {
	cfg := testutils.NewTestConfig()
	cfg.Security.RateLimitEnabled = false
	
	redisClient := testutils.NewTestRedisClient(t)
	limiter := middleware.NewRateLimiter(redisClient, cfg)
	rateLimitMiddleware := limiter.RateLimitMiddleware()
	
	// Should allow unlimited requests when disabled
	for i := 0; i < 20; i++ {
		req := testutils.MockHTTPRequest("POST", "/api/v1/auth/login", nil)
		w := httptest.NewRecorder()
		
		rateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})).ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
	}
}