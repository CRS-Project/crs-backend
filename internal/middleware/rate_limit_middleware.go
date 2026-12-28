package middleware

import (
	"net/http"
	"sync"
	"time"

	myerror "github.com/CRS-Project/crs-backend/internal/pkg/error"
	"github.com/CRS-Project/crs-backend/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	count       int
	windowStart time.Time
}

// rateLimiter is a simple fixed-window counter per key (e.g. client IP). A
// background goroutine periodically evicts expired entries so memory does
// not grow unbounded under sustained traffic from many distinct keys.
type rateLimiter struct {
	mu       sync.Mutex
	attempts map[string]*rateLimitEntry
	max      int
	window   time.Duration
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	rl := &rateLimiter{
		attempts: make(map[string]*rateLimitEntry),
		max:      max,
		window:   window,
	}
	go rl.cleanupLoop()
	return rl
}

func (rl *rateLimiter) cleanupLoop() {
	ticker := time.NewTicker(rl.window)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for key, entry := range rl.attempts {
			if now.Sub(entry.windowStart) > rl.window {
				delete(rl.attempts, key)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *rateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	entry, ok := rl.attempts[key]
	if !ok || now.Sub(entry.windowStart) > rl.window {
		rl.attempts[key] = &rateLimitEntry{count: 1, windowStart: now}
		return true
	}

	entry.count++
	return entry.count <= rl.max
}

// RateLimit throttles requests per client IP to at most maxAttempts within
// window, rejecting further requests with HTTP 429 until the window resets.
// A new, independent limiter is created each time RateLimit is called, so it
// should be called once per route at route-registration time (not per
// request) to keep its state across requests.
func (m Middleware) RateLimit(maxAttempts int, window time.Duration, msg string) gin.HandlerFunc {
	limiter := newRateLimiter(maxAttempts, window)

	return func(ctx *gin.Context) {
		if !limiter.allow(ctx.ClientIP()) {
			response.NewFailed(msg, myerror.New(msg, http.StatusTooManyRequests)).SendWithAbort(ctx)
			return
		}
		ctx.Next()
	}
}
