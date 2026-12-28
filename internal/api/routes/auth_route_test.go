package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CRS-Project/crs-backend/internal/api/controller"
	"github.com/CRS-Project/crs-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

type stubAuthController struct{}

func (stubAuthController) Login(ctx *gin.Context)                 { ctx.Status(http.StatusOK) }
func (stubAuthController) ForgetPassword(ctx *gin.Context)        { ctx.Status(http.StatusOK) }
func (stubAuthController) ChangePassword(ctx *gin.Context)        { ctx.Status(http.StatusOK) }
func (stubAuthController) ChangeCurrentPassword(ctx *gin.Context) { ctx.Status(http.StatusOK) }
func (stubAuthController) Me(ctx *gin.Context)                    { ctx.Status(http.StatusOK) }

var _ controller.AuthController = stubAuthController{}

func newAuthTestRouter(t *testing.T) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)

	engine := gin.New()
	Auth(engine, stubAuthController{}, middleware.New(nil))
	return engine
}

func doAuthRequest(engine *gin.Engine, method, path, remoteAddr string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.RemoteAddr = remoteAddr

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

// TestAuthLoginAndForgetPasswordAreRateLimited covers the fix for the
// unlimited brute-force / email-enumeration-spam gap found during the
// rate-limiting audit: both endpoints must reject further requests from the
// same client once their attempt limit is exceeded.
func TestAuthLoginAndForgetPasswordAreRateLimited(t *testing.T) {
	engine := newAuthTestRouter(t)

	for i := 0; i < 5; i++ {
		rec := doAuthRequest(engine, http.MethodPost, "/api/v1/auth/login", "203.0.113.50:1234")
		if rec.Code != http.StatusOK {
			t.Fatalf("login attempt %d: expected 200, got %d", i+1, rec.Code)
		}
	}
	if rec := doAuthRequest(engine, http.MethodPost, "/api/v1/auth/login", "203.0.113.50:1234"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding the login rate limit, got %d", rec.Code)
	}

	for i := 0; i < 3; i++ {
		rec := doAuthRequest(engine, http.MethodPost, "/api/v1/auth/forget", "203.0.113.60:1234")
		if rec.Code != http.StatusOK {
			t.Fatalf("forget-password attempt %d: expected 200, got %d", i+1, rec.Code)
		}
	}
	if rec := doAuthRequest(engine, http.MethodPost, "/api/v1/auth/forget", "203.0.113.60:1234"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding the forget-password rate limit, got %d", rec.Code)
	}
}
