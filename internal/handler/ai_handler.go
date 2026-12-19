package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/koffi-kawan/platform-backend/internal/model"
	"github.com/koffi-kawan/platform-backend/internal/service"
	"github.com/koffi-kawan/platform-backend/pkg/response"
)

// AIHandler handles raw HTTP requests destined for the internal AI Service.
type AIHandler struct {
	aiService service.AIService
}

// NewAIHandler creates a new AIHandler instance.
func NewAIHandler(aiService service.AIService) *AIHandler {
	return &AIHandler{aiService: aiService}
}

// Inference handles POST /api/v1/ai/inference.
func (h *AIHandler) Inference(c *gin.Context) {
	var req model.AIInferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Validation failed", gin.H{"details": err.Error()})
		return
	}

	res, err := h.aiService.RunInference(c.Request.Context(), req)
	if err != nil {
		var badReq *service.AIBadRequestError
		if errors.As(err, &badReq) {
			response.Error(c, badReq.StatusCode, badReq.Message, nil)
			return
		}
		if errors.Is(err, service.ErrAIServiceUnavailable) {
			response.Error(c, http.StatusBadGateway, "Asisten AI sedang tidak aktif atau bermasalah, silakan input manual.", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to process AI request", nil)
		return
	}

	response.Success(c, http.StatusOK, "AI inference completed", res)
}
