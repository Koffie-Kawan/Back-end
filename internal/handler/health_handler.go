package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/koffi-kawan/platform-backend/pkg/response"
)

// DBPinger abstracts database connectivity checks for health endpoints.
type DBPinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler handles health check requests.
type HealthHandler struct {
	appName string
	appEnv  string
	db      DBPinger
}

// NewHealthHandler creates a new HealthHandler instance.
func NewHealthHandler(appName, appEnv string, db DBPinger) *HealthHandler {
	return &HealthHandler{
		appName: appName,
		appEnv:  appEnv,
		db:      db,
	}
}

// Check handles GET /api/v1/health.
func (h *HealthHandler) Check(c *gin.Context) {
	dbStatus := "up"
	if h.db != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := h.db.Ping(ctx); err != nil {
			dbStatus = "down"
		}
	}

	response.Success(c, http.StatusOK, "Service is healthy", gin.H{
		"service":   h.appName,
		"env":       h.appEnv,
		"database":  dbStatus,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

