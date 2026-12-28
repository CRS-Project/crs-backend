package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CRS-Project/crs-backend/internal/api/controller"
	"github.com/CRS-Project/crs-backend/internal/middleware"
	myjwt "github.com/CRS-Project/crs-backend/internal/pkg/jwt"
	"github.com/gin-gonic/gin"
)

const userDisciplineRouteTestJWTSecret = "test-secret-key-for-user-discipline-route-tests-123"

type stubUserDisciplineController struct{}

func (stubUserDisciplineController) GetAll(ctx *gin.Context) { ctx.Status(http.StatusOK) }

var _ controller.UserDisciplineController = stubUserDisciplineController{}

func newUserDisciplineTestRouter(t *testing.T) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)
	t.Setenv("JWT_SECRET", userDisciplineRouteTestJWTSecret)
	t.Setenv("JWT_AUDIENCE", "crs-backend-test")

	engine := gin.New()
	UserDiscipline(engine, stubUserDisciplineController{}, middleware.New(nil))
	return engine
}

func userDisciplineRouteToken(t *testing.T, role string) string {
	t.Helper()

	t.Setenv("JWT_SECRET", userDisciplineRouteTestJWTSecret)
	t.Setenv("JWT_AUDIENCE", "crs-backend-test")

	token, err := myjwt.GenerateToken(map[string]string{
		"user_id": "11111111-1111-1111-1111-111111111111",
		"email":   "user@example.com",
		"role":    role,
	}, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	return token
}

func doUserDisciplineRequest(t *testing.T, engine *gin.Engine, method, path, token string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestUserDisciplineGetAllRequiresAuthentication(t *testing.T) {
	engine := newUserDisciplineTestRouter(t)

	rec := doUserDisciplineRequest(t, engine, http.MethodGet, "/api/v1/user-discipline", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without a token, got %d", rec.Code)
	}
}

func TestUserDisciplineGetAllAllowsAnyAuthenticatedRole(t *testing.T) {
	engine := newUserDisciplineTestRouter(t)

	for _, role := range []string{"CONTRACTOR", "REVIEWER", "SUPER ADMIN"} {
		token := userDisciplineRouteToken(t, role)
		rec := doUserDisciplineRequest(t, engine, http.MethodGet, "/api/v1/user-discipline", token)
		if rec.Code != http.StatusOK {
			t.Fatalf("role %s: expected 200, got %d", role, rec.Code)
		}
	}
}
