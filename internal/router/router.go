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
	KoffieHandler *handler.KoffieHandler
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

		// Public Koffie Kawan Customer Routes (Chatbot & Menu Catalog)
		if deps.KoffieHandler != nil {
			v1.GET("/menus", deps.KoffieHandler.ListMenus)
			v1.POST("/orders/chatbot", deps.KoffieHandler.CreateChatbotOrder)
			v1.POST("/orders/chatbot/unrecognized", deps.KoffieHandler.CreateUnrecognizedChatOrder)
		}

		// Protected Staff Routes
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

			if deps.KoffieHandler != nil {
				protected.GET("/bootstrap", deps.KoffieHandler.Bootstrap)
				protected.POST("/reset-demo", deps.KoffieHandler.ResetDemo)

				// Menu management (Pemilik)
				menus := protected.Group("/menus")
				menus.Use(middleware.AuthorizeRoles("pemilik"))
				{
					menus.POST("", deps.KoffieHandler.CreateMenu)
					menus.PUT("/:id", deps.KoffieHandler.UpdateMenu)
					menus.PATCH("/:id/toggle", deps.KoffieHandler.ToggleMenu)
				}

				// Bahan & Stok
				bahan := protected.Group("/bahan")
				{
					bahan.GET("", deps.KoffieHandler.ListBahan)
					bahan.POST("", deps.KoffieHandler.CreateBahan)
					bahan.PUT("/:id", deps.KoffieHandler.UpdateBahan)
					bahan.POST("/:id/in", deps.KoffieHandler.StockIn)
					bahan.POST("/:id/out", deps.KoffieHandler.StockOut)
				}
				protected.GET("/stock-logs", deps.KoffieHandler.ListStockLogs)

				// Pesanan / Orders
				orders := protected.Group("/orders")
				{
					orders.GET("", deps.KoffieHandler.ListOrders)
					orders.GET("/:id", deps.KoffieHandler.GetOrderByID)
					orders.POST("", deps.KoffieHandler.CreateOrder)
					orders.POST("/:id/pay", deps.KoffieHandler.PayOrder)
					orders.PATCH("/:id/status", deps.KoffieHandler.UpdateOrderStatus)
				}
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
