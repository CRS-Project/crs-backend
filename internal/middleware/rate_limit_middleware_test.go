package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func rateLimitTestRouter(maxAttempts int, window time.Duration) *gin.Engine {
	gin.SetMode(gin.TestMode)

	m := Middleware{}
	router := gin.New()
	router.GET("/limited", m.RateLimit(maxAttempts, window, "too many requests"), func(ctx *gin.Context) {
		ctx.Status(http.StatusOK)
	})
	return router
}

func doRateLimitedRequest(router *gin.Engine, remoteAddr string) int {
	req := httptest.NewRequest(http.MethodGet, "/limited", nil)
	req.RemoteAddr = remoteAddr

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code
}

func TestRateLimitRejectsAfterMaxAttemptsFromSameClient(t *testing.T) {
	router := rateLimitTestRouter(3, time.Minute)

	for i := 0; i < 3; i++ {
		code := doRateLimitedRequest(router, "203.0.113.10:12345")
		if code != http.StatusOK {
			t.Fatalf("attempt %d: expected 200, got %d", i+1, code)
		}
	}

	code := doRateLimitedRequest(router, "203.0.113.10:12345")
	if code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding the limit, got %d", code)
	}
}

func TestRateLimitTracksClientsIndependently(t *testing.T) {
	router := rateLimitTestRouter(1, time.Minute)

	if code := doRateLimitedRequest(router, "203.0.113.10:12345"); code != http.StatusOK {
		t.Fatalf("expected 200 for first client's first request, got %d", code)
	}
	if code := doRateLimitedRequest(router, "203.0.113.10:12345"); code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 for first client's second request, got %d", code)
	}
	if code := doRateLimitedRequest(router, "198.51.100.20:12345"); code != http.StatusOK {
		t.Fatalf("expected 200 for a different client's first request, got %d", code)
	}
}
