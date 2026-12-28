package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func corsTestRouter(t *testing.T, allowedOriginsEnv string) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	t.Setenv("ALLOWED_ORIGINS", allowedOriginsEnv)

	router := gin.New()
	router.Use(CORSMiddleware())
	router.GET("/ping", func(ctx *gin.Context) {
		ctx.Status(http.StatusOK)
	})
	return router
}

func doCORSRequest(router *gin.Engine, origin string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCORSAllowsOnlyAllowListedOrigin(t *testing.T) {
	router := corsTestRouter(t, "https://app.example.com")

	rec := doCORSRequest(router, "https://app.example.com")
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Fatalf("expected allow-listed origin to be echoed back, got %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("expected credentials allowed for an allow-listed origin, got %q", got)
	}
}

func TestCORSRejectsNonAllowListedOrigin(t *testing.T) {
	router := corsTestRouter(t, "https://app.example.com")

	rec := doCORSRequest(router, "https://evil.example.com")
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no Access-Control-Allow-Origin for a non-allow-listed origin, got %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Fatalf("expected no Access-Control-Allow-Credentials for a non-allow-listed origin, got %q", got)
	}
}

func TestCORSBlocksAllOriginsWhenAllowListIsEmpty(t *testing.T) {
	router := corsTestRouter(t, "")

	rec := doCORSRequest(router, "https://app.example.com")
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no Access-Control-Allow-Origin when ALLOWED_ORIGINS is empty, got %q", got)
	}
}
