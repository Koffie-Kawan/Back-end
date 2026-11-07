package model

// AIInferenceRequest represents a request sent to the internal Python FastAPI AI service.
type AIInferenceRequest struct {
	Task    string                 `json:"task" binding:"required"`
	Payload map[string]interface{} `json:"payload" binding:"required"`
}

// AIInferenceResponse represents the response received from the AI service.
type AIInferenceResponse struct {
	Success bool                   `json:"success"`
	Result  map[string]interface{} `json:"result,omitempty"`
	Error   string                 `json:"error,omitempty"`
}

