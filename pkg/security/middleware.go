// Security middleware: API key auth, HMAC signing, rate limiting
package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

// Middleware provides authentication and security features
type Middleware struct {
	apiKey        string
	allowInsecure bool
	limiter       map[string]*rate.Limiter
	rateLimit     int
	window        time.Duration
}

// NewMiddleware creates a security middleware instance
func NewMiddleware(apiKey string, rateLimit int, window time.Duration) *Middleware {
	return &Middleware{
		apiKey:    apiKey,
		limiter:   make(map[string]*rate.Limiter),
		rateLimit: rateLimit,
		window:    window,
	}
}

// AuthMiddleware validates API key and timestamp
func (m *Middleware) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract API key from header
		providedKey := r.Header.Get("X-API-Key")
		if providedKey == "" {
			providedKey = r.Header.Get("Authorization")
			if strings.HasPrefix(providedKey, "Bearer ") {
				providedKey = strings.TrimPrefix(providedKey, "Bearer ")
			}
		}
		
		if providedKey == "" {
			http.Error(w, `{"error": "missing API key"}`, http.StatusUnauthorized)
			return
		}
		
		// In production, use constant-time comparison
		if !secureCompare(providedKey, m.apiKey) {
			http.Error(w, `{"error": "invalid API key"}`, http.StatusUnauthorized)
			return
		}
		
		// Optional HMAC verification (if X-Signature header present)
		sig := r.Header.Get("X-Signature")
		timestamp := r.Header.Get("X-Timestamp")
		
		if sig != "" && timestamp != "" {
			if err := m.verifyHMAC(r, sig, timestamp); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusUnauthorized)
				return
			}
		}
		
		next.ServeHTTP(w, r)
	})
}

// RateLimitMiddleware implements rate limiting per IP/key
func (m *Middleware) RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Use API key as identifier if available, else IP
		key := r.Header.Get("X-API-Key")
		if key == "" {
			key = r.Header.Get("Authorization")
			if strings.HasPrefix(key, "Bearer ") {
				key = strings.TrimPrefix(key, "Bearer ")
			}
		}
		if key == "" {
			key = r.RemoteAddr
		}
		
		limiter := m.getLimiter(key)
		if !limiter.Allow() {
			http.Error(w, `{"error": "rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// LoggingMiddleware logs all requests
func (m *Middleware) LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Wrap response writer to capture status code
		wrapped := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		
		next.ServeHTTP(wrapped, r)
		
		// Log the request
		fmt.Printf("[%s] %s %s %d %v\n",
			time.Now().Format("2006-01-02 15:04:05"),
			r.Method,
			r.URL.Path,
			wrapped.statusCode,
			time.Since(start),
		)
	})
}

// Helpers
func (m *Middleware) getLimiter(key string) *rate.Limiter {
	// Simple implementation - in production use Redis or similar
	if limiter, exists := m.limiter[key]; exists {
		return limiter
	}
	
	limiter := rate.NewLimiter(rate.Every(m.window/time.Duration(m.rateLimit)), m.rateLimit)
	m.limiter[key] = limiter
	return limiter
}

func (m *Middleware) verifyHMAC(r *http.Request, sig string, timestamp string) error {
	// Check timestamp is within 5 minutes
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp")
	}
	
	now := time.Now().Unix()
	if now-ts > 300 || now < ts {
		return fmt.Errorf("timestamp expired or invalid")
	}
	
	// Build expected signature
	body := r.Method + r.URL.Path + timestamp + m.apiKey
	h := hmac.New(sha256.New, []byte(m.apiKey))
	h.Write([]byte(body))
	expected := hex.EncodeToString(h.Sum(nil))
	
	if !secureCompare(sig, expected) {
		return fmt.Errorf("invalid signature")
	}
	
	return nil
}

func secureCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}
	return result == 0
}

// responseRecorder wraps http.ResponseWriter to capture status code
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}
