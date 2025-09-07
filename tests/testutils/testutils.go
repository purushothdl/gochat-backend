package testutils

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/purushothdl/gochat-backend/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type TestConfig struct {
	RedisURL string
}

func NewTestConfig() *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			Port:            "8080",
			Env:             "test",
			ReadTimeout:     5 * time.Second,
			WriteTimeout:    10 * time.Second,
			IdleTimeout:     120 * time.Second,
			ShutdownTimeout: 30 * time.Second,
		},
		Security: config.SecurityConfig{
			BcryptCost:        4, // Faster for tests
			MaxDevicesPerUser: 3,
			RateLimitEnabled:  true,
			WebSocketOrigins:  []string{"http://localhost:3000", "ws://localhost:8081"},
		},
	}
}

func NewTestRedisClient(t *testing.T) *redis.Client {
	t.Helper()
	
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   1, // Use different DB for tests
	})
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	err := client.Ping(ctx).Err()
	require.NoError(t, err, "Failed to connect to test Redis")
	
	t.Cleanup(func() {
		client.FlushDB(context.Background())
		client.Close()
	})
	
	return client
}

func MockHTTPRequest(method, path string, headers map[string]string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	
	return req
}

func AssertRateLimitHeaders(t *testing.T, w *httptest.ResponseRecorder, limit, remaining int, resetTime int64) {
	t.Helper()
	
	assert.Equal(t, strconv.Itoa(limit), w.Header().Get("X-RateLimit-Limit"))
	assert.Equal(t, strconv.Itoa(remaining), w.Header().Get("X-RateLimit-Remaining"))
	assert.Equal(t, strconv.FormatInt(resetTime, 10), w.Header().Get("X-RateLimit-Reset"))
}

func AssertSecurityHeaders(t *testing.T, w *httptest.ResponseRecorder, isProduction bool) {
	t.Helper()
	
	headers := w.Header()
	
	assert.Equal(t, "nosniff", headers.Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", headers.Get("X-Frame-Options"))
	assert.Equal(t, "1; mode=block", headers.Get("X-XSS-Protection"))
	assert.Equal(t, "strict-origin-when-cross-origin", headers.Get("Referrer-Policy"))
	assert.Equal(t, "camera=(), microphone=(), geolocation=(), payment=()", headers.Get("Permissions-Policy"))
	assert.Equal(t, "GoChat", headers.Get("Server"))
	
	if isProduction {
		assert.Contains(t, headers.Get("Content-Security-Policy"), "default-src 'self'")
		assert.Contains(t, headers.Get("Strict-Transport-Security"), "max-age=31536000")
	} else {
		assert.Contains(t, headers.Get("Content-Security-Policy"), "default-src *")
		assert.NotContains(t, headers.Get("Strict-Transport-Security"), "max-age")
	}
}

func NewTestLogger(t *testing.T) *slog.Logger {
	t.Helper()
	
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
}