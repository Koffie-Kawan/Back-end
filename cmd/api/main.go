package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/koffi-kawan/platform-backend/internal/config"
	"github.com/koffi-kawan/platform-backend/internal/handler"
	"github.com/koffi-kawan/platform-backend/internal/repository"
	"github.com/koffi-kawan/platform-backend/internal/router"
	"github.com/koffi-kawan/platform-backend/internal/service"
	"github.com/koffi-kawan/platform-backend/pkg/database"
	"github.com/koffi-kawan/platform-backend/pkg/logger"
	"github.com/koffi-kawan/platform-backend/pkg/security"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	log := logger.New(cfg.AppEnv)
	log.Info("starting application",
		slog.String("app", cfg.AppName),
		slog.String("env", cfg.AppEnv),
		slog.String("port", cfg.AppPort),
		slog.String("db_driver", cfg.DBDriver),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var (
		dbPool     *pgxpool.Pool
		userRepo   repository.UserRepository
		koffieRepo repository.KoffieRepository
	)

	if cfg.DBDriver != "memory" {
		pool, pgErr := database.NewPostgresPool(ctx, database.Config{
			URL:             cfg.DatabaseURL,
			MaxConns:        cfg.DBMaxConns,
			MinConns:        cfg.DBMinConns,
			MaxConnLifetime: cfg.DBMaxConnLifetime,
			MaxConnIdleTime: cfg.DBMaxConnIdleTime,
		})
		if pgErr != nil {
			if cfg.DBDriver == "postgres" || cfg.AppEnv == "production" {
				log.Error("failed to initialize PostgreSQL connection pool", slog.Any("error", pgErr))
				os.Exit(1)
			}
			log.Warn("PostgreSQL unreachable in development mode; falling back to in-memory repository", slog.Any("error", pgErr))
		} else {
			dbPool = pool
			defer dbPool.Close()
			log.Info("connected to PostgreSQL database")
		}
	}

	if dbPool != nil {
		userRepo = repository.NewUserRepository(dbPool)
		koffieRepo = repository.NewPostgresKoffieRepository(dbPool)
		if err := repository.EnsurePostgresSchemaAndSeed(ctx, dbPool, userRepo, koffieRepo); err != nil {
			log.Error("failed to bootstrap PostgreSQL schema/seed", slog.Any("error", err))
			os.Exit(1)
		}
		log.Info("PostgreSQL schema and initial Koffie Kawan dataset verified")
	} else {
		log.Info("using in-memory repository with default Koffie Kawan seed data")
		userRepo = repository.NewMemoryUserRepository()
		koffieRepo = repository.NewMemoryKoffieRepository()
	}

	// Security & Auth Manager
	jwtManager := security.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiresIn, cfg.AppName)

	// Services
	authService := service.NewAuthService(userRepo, jwtManager)
	userService := service.NewUserService(userRepo)
	aiService := service.NewAIService(cfg.AIServiceURL, cfg.AIServiceAPIKey, cfg.AIServiceTimeout)
	koffieService := service.NewKoffieService(koffieRepo, aiService)

	// Handlers
	var pinger handler.DBPinger
	if dbPool != nil {
		pinger = dbPool
	}
	healthHandler := handler.NewHealthHandler(cfg.AppName, cfg.AppEnv, pinger)
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	koffieHandler := handler.NewKoffieHandler(koffieService)
	aiHandler := handler.NewAIHandler(aiService)

	// Router
	engine := router.New(router.Dependencies{
		Config:        cfg,
		Logger:        log,
		JWTManager:    jwtManager,
		HealthHandler: healthHandler,
		AuthHandler:   authHandler,
		UserHandler:   userHandler,
		KoffieHandler: koffieHandler,
		AIHandler:     aiHandler,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("HTTP server listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("HTTP server failed", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Info("shutting down server...", slog.String("signal", sig.String()))

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("server forced to shutdown", slog.Any("error", err))
		os.Exit(1)
	}

	log.Info("server exited gracefully")
}
