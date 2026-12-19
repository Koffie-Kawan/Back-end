package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/koffi-kawan/platform-backend/pkg/response"
	"github.com/koffi-kawan/platform-backend/pkg/security"
)

const (
	ContextUserIDKey = "user_id"
	ContextEmailKey  = "user_email"
	ContextRoleKey   = "user_role"
)

// Authenticate validates Bearer JWT tokens and attaches user claims to the Gin context.
func Authenticate(jwtManager *security.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, "Missing authorization header", nil)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Error(c, http.StatusUnauthorized, "Invalid authorization header format", nil)
			return
		}

		claims, err := jwtManager.ValidateToken(strings.TrimSpace(parts[1]))
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Invalid or expired token", nil)
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextEmailKey, claims.Email)
		c.Set(ContextRoleKey, claims.Role)
		c.Next()
	}
}

func normalizeRole(r string) string {
	switch strings.ToLower(strings.TrimSpace(r)) {
	case "owner", "pemilik":
		return "owner"
	case "cashier", "kasir":
		return "cashier"
	default:
		return strings.ToLower(strings.TrimSpace(r))
	}
}

// AuthorizeRoles restricts endpoint access to users possessing one of the allowed roles.
func AuthorizeRoles(allowedRoles ...string) gin.HandlerFunc {
	roleMap := make(map[string]bool, len(allowedRoles))
	for _, r := range allowedRoles {
		roleMap[normalizeRole(r)] = true
	}

	return func(c *gin.Context) {
		roleVal, exists := c.Get(ContextRoleKey)
		if !exists {
			response.Error(c, http.StatusForbidden, "Access denied", nil)
			return
		}

		role, ok := roleVal.(string)
		if !ok || !roleMap[normalizeRole(role)] {
			response.Error(c, http.StatusForbidden, "Insufficient permissions", nil)
			return
		}

		c.Next()
	}
}

