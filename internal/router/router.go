package router

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/koffi-kawan/platform-backend/internal/config"
	"github.com/koffi-kawan/platform-backend/internal/handler"
	"github.com/koffi-kawan/platform-backend/internal/middleware"
	"github.com/koffi-kawan/platform-backend/pkg/response"
	"github.com/koffi-kawan/platform-backend/pkg/security"
)

// Dependencies bundles handlers and security managers needed to configure routes.
type Dependencies struct {
	Config        *config.Config
	Logger        *slog.Logger
	JWTManager    *security.JWTManager
	HealthHandler *handler.HealthHandler
	AuthHandler   *handler.AuthHandler
	UserHandler   *handler.UserHandler
	AIHandler     *handler.AIHandler
}

// New initializes the Gin engine with global middlewares and /api/v1 routes.
func New(deps Dependencies) *gin.Engine {
	if deps.Config.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global Middlewares
	r.Use(middleware.RequestID())
	r.Use(middleware.Recovery(deps.Logger))
	r.Use(middleware.RequestLogger(deps.Logger))
	r.Use(middleware.CORS(deps.Config.CORSAllowedOrigins))
	r.Use(middleware.RateLimiter(deps.Config.RateLimitRPS, deps.Config.RateLimitBurst))

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "Route not found", nil)
	})

	v1 := r.Group("/api/v1")
	{
		// Health Check
		v1.GET("/health", deps.HealthHandler.Check)

		// Public Auth Routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", deps.AuthHandler.Register)
			auth.POST("/login", deps.AuthHandler.Login)
		}

		// Protected Routes
		protected := v1.Group("")
		protected.Use(middleware.Authenticate(deps.JWTManager))
		{
			users := protected.Group("/users")
			{
				users.GET("", deps.UserHandler.List)
				users.GET("/:id", deps.UserHandler.GetByID)
				users.PUT("/:id", deps.UserHandler.Update)
				users.DELETE("/:id", deps.UserHandler.Delete)
			}

			if deps.AIHandler != nil {
				ai := protected.Group("/ai")
				{
					ai.POST("/inference", deps.AIHandler.Inference)
				}
			}
		}
	}

	return r
}

