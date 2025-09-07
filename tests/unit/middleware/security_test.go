package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/purushothdl/gochat-backend/internal/transport/http/middleware"
	"github.com/purushothdl/gochat-backend/tests/testutils"
	"github.com/stretchr/testify/assert"
)

func TestSecurityMiddleware_ProductionEnvironment(t *testing.T) {
	cfg := testutils.NewTestConfig()
	cfg.Server.Env = "production"
	
	secMiddleware := middleware.NewSecurityMiddleware(cfg)
	securityMiddleware := secMiddleware.Security()
	
	req := testutils.MockHTTPRequest("GET", "/api/v1/users/profile", nil)
	w := httptest.NewRecorder()
	
	securityMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, req)
	
	testutils.AssertSecurityHeaders(t, w, true)
	
	// Verify production-specific CSP
	csp := w.Header().Get("Content-Security-Policy")
	assert.Contains(t, csp, "default-src 'self'")
	assert.Contains(t, csp, "connect-src 'self' wss: https:")
	assert.Contains(t, csp, "frame-ancestors 'none'")
	
	// Verify HSTS is present
	hsts := w.Header().Get("Strict-Transport-Security")
	assert.Contains(t, hsts, "max-age=31536000")
	assert.Contains(t, hsts, "includeSubDomains")
	assert.Contains(t, hsts, "preload")
}

func TestSecurityMiddleware_DevelopmentEnvironment(t *testing.T) {
	cfg := testutils.NewTestConfig()
	cfg.Server.Env = "development"
	
	secMiddleware := middleware.NewSecurityMiddleware(cfg)
	securityMiddleware := secMiddleware.Security()
	
	req := testutils.MockHTTPRequest("GET", "/api/v1/users/profile", nil)
	w := httptest.NewRecorder()
	
	securityMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, req)
	
	testutils.AssertSecurityHeaders(t, w, false)
	
	// Verify development CSP is more permissive
	csp := w.Header().Get("Content-Security-Policy")
	assert.Contains(t, csp, "default-src *")
	assert.Contains(t, csp, "data:")
	assert.Contains(t, csp, "blob:")
	assert.Contains(t, csp, "unsafe-inline")
	assert.Contains(t, csp, "unsafe-eval")
	
	// HSTS should not be present in development
	hsts := w.Header().Get("Strict-Transport-Security")
	assert.Empty(t, hsts)
}

func TestSecurityMiddleware_StaticResourceCacheControl(t *testing.T) {
	cfg := testutils.NewTestConfig()
	secMiddleware := middleware.NewSecurityMiddleware(cfg)
	securityMiddleware := secMiddleware.Security()
	
	staticPaths := []string{
		"/static/style.css",
		"/js/app.js", 
		"/images/logo.png",
		"/favicon.ico",
	}
	
	for _, path := range staticPaths {
		t.Run("Static_"+path, func(t *testing.T) {
			req := testutils.MockHTTPRequest("GET", path, nil)
			w := httptest.NewRecorder()
			
			securityMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})).ServeHTTP(w, req)
			
			// Static resources should not have cache control headers
			cacheControl := w.Header().Get("Cache-Control")
			assert.Empty(t, cacheControl)
			
			pragma := w.Header().Get("Pragma")
			assert.Empty(t, pragma)
			
			expires := w.Header().Get("Expires")
			assert.Empty(t, expires)
		})
	}
}

func TestSecurityMiddleware_DynamicResourceCacheControl(t *testing.T) {
	cfg := testutils.NewTestConfig()
	secMiddleware := middleware.NewSecurityMiddleware(cfg)
	securityMiddleware := secMiddleware.Security()
	
	apiPaths := []string{
		"/api/v1/users/profile",
		"/api/v1/rooms",
		"/api/v1/messages",
		"/health",
	}
	
	for _, path := range apiPaths {
		t.Run("Dynamic_"+path, func(t *testing.T) {
			req := testutils.MockHTTPRequest("GET", path, nil)
			w := httptest.NewRecorder()
			
			securityMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})).ServeHTTP(w, req)
			
			// Dynamic resources should have no-cache headers
			cacheControl := w.Header().Get("Cache-Control")
			assert.Equal(t, "no-store, no-cache, must-revalidate, proxy-revalidate", cacheControl)
			
			pragma := w.Header().Get("Pragma")
			assert.Equal(t, "no-cache", pragma)
			
			expires := w.Header().Get("Expires")
			assert.Equal(t, "0", expires)
		})
	}
}

func TestSecurityMiddleware_HeaderOrder(t *testing.T) {
	cfg := testutils.NewTestConfig()
	secMiddleware := middleware.NewSecurityMiddleware(cfg)
	securityMiddleware := secMiddleware.Security()
	
	req := testutils.MockHTTPRequest("GET", "/api/v1/test", nil)
	w := httptest.NewRecorder()
	
	securityMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Custom-Header", "custom-value")
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, req)
	
	// Verify security headers are applied
	expectedHeaders := []string{
		"Content-Security-Policy",
		"X-Content-Type-Options",
		"X-Frame-Options", 
		"X-XSS-Protection",
		"Referrer-Policy",
		"Permissions-Policy",
		"Server",
		"Cache-Control",
		"Pragma",
		"Expires",
	}
	
	for _, header := range expectedHeaders {
		assert.NotEmpty(t, w.Header().Get(header), "Header %s should be present", header)
	}
	
	// Verify custom header is preserved
	assert.Equal(t, "custom-value", w.Header().Get("X-Custom-Header"))
}

func TestSecurityMiddleware_PotentiallySensitiveHeadersRemoved(t *testing.T) {
	cfg := testutils.NewTestConfig()
	secMiddleware := middleware.NewSecurityMiddleware(cfg)
	securityMiddleware := secMiddleware.Security()
	
	req := testutils.MockHTTPRequest("GET", "/api/v1/test", nil)
	w := httptest.NewRecorder()
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Add potentially sensitive headers
		w.Header().Set("X-Powered-By", "GoChat/1.0")
		w.Header().Set("X-AspNet-Version", "4.0.30319")
		w.Header().Set("Server", "nginx/1.18.0")
		w.Header().Set("X-Generator", "WordPress 5.8")
		w.WriteHeader(http.StatusOK)
	})
	
	securityMiddleware(handler).ServeHTTP(w, req)
	
	// Verify sensitive headers are removed
	assert.Empty(t, w.Header().Get("X-Powered-By"))
	assert.Empty(t, w.Header().Get("X-AspNet-Version"))
	assert.Equal(t, "GoChat", w.Header().Get("Server"))
	assert.Empty(t, w.Header().Get("X-Generator"))
}

func TestSecurityMiddleware_MiddlewareChain(t *testing.T) {
	cfg := testutils.NewTestConfig()
	secMiddleware := middleware.NewSecurityMiddleware(cfg)
	securityMiddleware := secMiddleware.Security()
	
	// Test that middleware properly chains to next handler
	req := testutils.MockHTTPRequest("GET", "/api/v1/test", nil)
	w := httptest.NewRecorder()
	
	called := false
	securityMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("response body"))
	})).ServeHTTP(w, req)
	
	assert.True(t, called, "Next handler should be called")
	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, "response body", w.Body.String())
}