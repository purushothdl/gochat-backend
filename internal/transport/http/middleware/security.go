package middleware

import (
	"net/http"
	"strings"

	"github.com/purushothdl/gochat-backend/internal/config"
)

// SecurityMiddleware adds security headers to HTTP responses
type SecurityMiddleware struct {
	config *config.Config
}

// NewSecurityMiddleware creates a new security middleware instance
func NewSecurityMiddleware(cfg *config.Config) *SecurityMiddleware {
	return &SecurityMiddleware{
		config: cfg,
	}
}

// Security adds security headers to the response
func (sm *SecurityMiddleware) Security() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Apply security headers
			sm.applySecurityHeaders(w, r)
			
			next.ServeHTTP(w, r)
		})
	}
}

// applySecurityHeaders applies security headers based on environment
func (sm *SecurityMiddleware) applySecurityHeaders(w http.ResponseWriter, r *http.Request) {
	headers := w.Header()
	
	// Content Security Policy (CSP)
	// Development: More permissive, Production: Strict
	if sm.config.Server.Env == "production" {
		headers.Set("Content-Security-Policy", 
			"default-src 'self'; "+
			"script-src 'self' 'unsafe-inline' 'unsafe-eval'; "+
			"style-src 'self' 'unsafe-inline'; "+
			"img-src 'self' data: https:; "+
			"font-src 'self'; "+
			"connect-src 'self' wss: https:; "+
			"frame-ancestors 'none'; "+
			"form-action 'self';")
	} else {
		headers.Set("Content-Security-Policy", 
			"default-src * data: blob: 'unsafe-inline' 'unsafe-eval'")
	}
	
	// Prevent MIME type sniffing
	headers.Set("X-Content-Type-Options", "nosniff")
	
	// Prevent clickjacking
	headers.Set("X-Frame-Options", "DENY")
	
	// Enable XSS protection in browsers
	headers.Set("X-XSS-Protection", "1; mode=block")
	
	// Referrer policy
	headers.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	
	// Remove server information
	headers.Set("Server", "GoChat")
	
	// HSTS in production (when HTTPS is enabled)
	if sm.config.Server.Env == "production" {
		headers.Set("Strict-Transport-Security", 
			"max-age=31536000; includeSubDomains; preload")
	}
	
	// Permissions policy
	headers.Set("Permissions-Policy", 
		"camera=(), microphone=(), geolocation=(), payment=()")
	
	// Remove potentially sensitive headers
	headers.Del("X-Powered-By")
	
	// Add cache control for dynamic content
	if !sm.isStaticResource(r.URL.Path) {
		headers.Set("Cache-Control", "no-store, no-cache, must-revalidate, proxy-revalidate")
		headers.Set("Pragma", "no-cache")
		headers.Set("Expires", "0")
	}
}

// isStaticResource checks if the path is for a static resource
func (sm *SecurityMiddleware) isStaticResource(path string) bool {
	staticExtensions := []string{
		".css", ".js", ".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico",
		".woff", ".woff2", ".ttf", ".eot", ".mp4", ".webm", ".mp3",
	}
	
	for _, ext := range staticExtensions {
		if strings.HasSuffix(strings.ToLower(path), ext) {
			return true
		}
	}
	
	return false
}

// Global security middleware instance
var globalSecurityMiddleware *SecurityMiddleware

// InitializeSecurityMiddleware initializes the global security middleware
func InitializeSecurityMiddleware(cfg *config.Config) {
	globalSecurityMiddleware = NewSecurityMiddleware(cfg)
}

// Security returns the security middleware
func Security() func(http.Handler) http.Handler {
	if globalSecurityMiddleware == nil {
		// If security middleware is not initialized, return a no-op middleware
		return func(next http.Handler) http.Handler {
			return next
		}
	}
	return globalSecurityMiddleware.Security()
}