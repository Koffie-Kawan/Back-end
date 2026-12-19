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

		// Public Menu Catalog
		if deps.KoffieHandler != nil {
			v1.GET("/menus", deps.KoffieHandler.ListMenus)
		}

		// Protected Staff Routes (Owner & Cashier)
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

				// Menus management (Owner / Pemilik)
				menus := protected.Group("/menus")
				menus.Use(middleware.AuthorizeRoles("owner", "pemilik"))
				{
					menus.POST("", deps.KoffieHandler.CreateMenu)
					menus.PUT("/:id", deps.KoffieHandler.UpdateMenu)
					menus.PATCH("/:id/toggle", deps.KoffieHandler.ToggleMenu)
					menus.DELETE("/:id", deps.KoffieHandler.DeleteMenu)
				}

				// Ingredients & Stock Movements
				protected.GET("/ingredients", deps.KoffieHandler.ListIngredients)
				protected.GET("/movements", deps.KoffieHandler.ListMovements)
				ingredientsOwner := protected.Group("/ingredients")
				ingredientsOwner.Use(middleware.AuthorizeRoles("owner", "pemilik"))
				{
					ingredientsOwner.POST("", deps.KoffieHandler.CreateIngredient)
					ingredientsOwner.PUT("/:id", deps.KoffieHandler.UpdateIngredient)
					ingredientsOwner.POST("/:id/stock", deps.KoffieHandler.MutateStock)
					ingredientsOwner.DELETE("/:id", deps.KoffieHandler.DeleteIngredient)
				}

				// Recipes
				protected.GET("/recipes", deps.KoffieHandler.ListRecipes)
				recipesOwner := protected.Group("/recipes")
				recipesOwner.Use(middleware.AuthorizeRoles("owner", "pemilik"))
				{
					recipesOwner.POST("", deps.KoffieHandler.CreateRecipe)
					recipesOwner.PUT("/:id", deps.KoffieHandler.UpdateRecipe)
					recipesOwner.DELETE("/:id", deps.KoffieHandler.DeleteRecipe)
				}

				// Transactions / POS Orders (accessible by both Owner and Cashier)
				txs := protected.Group("/transactions")
				{
					txs.GET("", deps.KoffieHandler.ListTransactions)
					txs.GET("/:id", deps.KoffieHandler.GetTransactionByID)
					txs.POST("", deps.KoffieHandler.CreateTransaction)
				}
				// Alias /orders -> /transactions for backward compatibility with API_CONTRACT.md
				orders := protected.Group("/orders")
				{
					orders.GET("", deps.KoffieHandler.ListTransactions)
					orders.GET("/:id", deps.KoffieHandler.GetTransactionByID)
					orders.POST("", deps.KoffieHandler.CreateTransaction)
				}

				// AI Business Assistant Chat & History (accessible by both Owner and Cashier; role enforced via JWT)
				aiGroup := protected.Group("/ai")
				{
					aiGroup.POST("/chat", deps.KoffieHandler.ChatWithAI)
					aiGroup.GET("/history", deps.KoffieHandler.ListAIHistory)
					aiGroup.DELETE("/history", deps.KoffieHandler.ClearAIHistory)
					if deps.AIHandler != nil {
						aiGroup.POST("/inference", deps.AIHandler.Inference)
					}
				}

				// Data Science Stock Prediction & Analytics (Owner / Pemilik)
				analyticsGroup := protected.Group("/analytics")
				analyticsGroup.Use(middleware.AuthorizeRoles("owner", "pemilik"))
				{
					analyticsGroup.GET("/stock-prediction", deps.KoffieHandler.StockPrediction)
				}
			} else if deps.AIHandler != nil {
				protected.POST("/ai/inference", deps.AIHandler.Inference)
			}
		}
	}

	return r
}
