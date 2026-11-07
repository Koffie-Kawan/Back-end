package response

import (
	"github.com/gin-gonic/gin"
)

// APIResponse represents the standard API response structure.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

// Success sends a standardized successful JSON response.
func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	if data == nil {
		data = gin.H{}
	}
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error sends a standardized error JSON response and aborts the Gin context if needed.
func Error(c *gin.Context, statusCode int, message string, errs interface{}) {
	if errs == nil {
		errs = gin.H{}
	}
	c.AbortWithStatusJSON(statusCode, APIResponse{
		Success: false,
		Message: message,
		Errors:  errs,
	})
}

