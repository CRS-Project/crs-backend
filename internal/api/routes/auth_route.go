package routes

import (
	"time"

	"github.com/CRS-Project/crs-backend/internal/api/controller"
	"github.com/CRS-Project/crs-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func Auth(app *gin.Engine, authcontroller controller.AuthController, middleware middleware.Middleware) {
	routes := app.Group("/api/v1/auth")
	{
		routes.POST("/login", middleware.RateLimit(5, time.Minute, "too many login attempts, please try again later"), authcontroller.Login)
		routes.POST("/forget", middleware.RateLimit(3, 5*time.Minute, "too many password reset requests, please try again later"), authcontroller.ForgetPassword)
		routes.POST("/change", authcontroller.ChangePassword)
		routes.POST("/change-password", middleware.Authenticate(), authcontroller.ChangeCurrentPassword)
		routes.GET("/me", middleware.Authenticate(), authcontroller.Me)
	}
}
